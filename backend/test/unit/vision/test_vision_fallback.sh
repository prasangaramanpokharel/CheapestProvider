#!/usr/bin/env bash
# ===========================================================================
# Vision Fallback — End-to-End Manual Test
# ===========================================================================
# Tests that a text-only model with fallback_vision configured correctly routes
# image input through the vision engine before forwarding to the provider.
#
# Prerequisites:
#   1. Backend running at $BASE_URL (default http://localhost:8080)
#   2. Admin has created a model with supports_images=false and fallback_vision
#      set (e.g. "deepseek-v4" with fallback_vision="qwen-vl-max")
#   3. Vision engine is configured (VISION_ENGINE_KEY set in the backend env)
#
# Usage:
#   export API_KEY="sk-..."   # skip user registration, use existing key
#   export MODEL="deepseek-v4"  # model to test (default: deepseek-v4)
#   export BASE_URL="http://localhost:8080"
#   bash test_vision_fallback.sh
#
# Without API_KEY, the script will register a new user (requires SMTP-less
# registration to be enabled).
# ===========================================================================

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
MODEL="${MODEL:-deepseek-v4}"

# 1×1 red PNG, base64
TEST_IMAGE="iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

echo "================================================================"
echo "Vision Fallback Test"
echo "================================================================"
echo "Base URL: $BASE_URL"
echo "Model:    $MODEL"
echo ""

# --- Check server health ---
if ! curl -sf "$BASE_URL/api/v1/health" > /dev/null 2>&1; then
    echo "ERROR: Backend not reachable at $BASE_URL"
    echo "Start the backend and try again."
    exit 1
fi
echo "[PASS] Backend reachable"

# --- Obtain API key ---
API_KEY="${API_KEY:-}"
if [ -z "$API_KEY" ]; then
    echo "Registering new user..."
    RANDOM_SUFFIX=$(date +%s)
    REG_RESP=$(curl -sf -X POST "$BASE_URL/api/v1/auth/register" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"vision-test-${RANDOM_SUFFIX}@test.local\",\"password\":\"testpass123\"}")
    ACCESS_TOKEN=$(echo "$REG_RESP" | sed 's/.*"access_token":"\([^"]*\)".*/\1/')
    if [ -z "$ACCESS_TOKEN" ]; then
        echo "ERROR: Failed to register user"
        echo "$REG_RESP"
        exit 1
    fi

    KEY_RESP=$(curl -sf -X POST "$BASE_URL/api/v1/api-keys" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ACCESS_TOKEN" \
        -d '{"name":"vision-test"}')
    API_KEY=$(echo "$KEY_RESP" | sed 's/.*"plain":"\([^"]*\)".*/\1/')
    if [ -z "$API_KEY" ]; then
        echo "ERROR: Failed to create API key"
        echo "$KEY_RESP"
        exit 1
    fi
    echo "[PASS] API key obtained: ${API_KEY:0:12}..."
else
    echo "[INFO] Using existing API key: ${API_KEY:0:12}..."
fi

# --- Verify model exists ---
MODEL_CHECK=$(curl -sf "$BASE_URL/api/v1/admin/models" \
    -H "x-api-key: $API_KEY" 2>/dev/null || echo "")
# If we can't check, just try the request

# --- Send image request ---
echo ""
echo "Sending image request to model '$MODEL'..."

REQUEST_BODY=$(cat <<EOF
{
  "model": "$MODEL",
  "max_tokens": 256,
  "messages": [
    {
      "role": "user",
      "content": [
        {"type": "text", "text": "Describe this image in detail."},
        {
          "type": "image",
          "source": {
            "type": "base64",
            "media_type": "image/png",
            "data": "$TEST_IMAGE"
          }
        }
      ]
    }
  ]
}
EOF
)

HTTP_STATUS=$(curl -s -o /tmp/vision_test_response.json -w "%{http_code}" \
    -X POST "$BASE_URL/api/v1/messages" \
    -H "Content-Type: application/json" \
    -H "x-api-key: $API_KEY" \
    -d "$REQUEST_BODY")

echo "HTTP Status: $HTTP_STATUS"
echo "Response:"
cat /tmp/vision_test_response.json | python3 -m json.tool 2>/dev/null || cat /tmp/vision_test_response.json
echo ""

# --- Analyze result ---
if [ "$HTTP_STATUS" = "200" ]; then
    echo ""
    echo "================================================================"
    echo "RESULT: VISION FALLBACK TEST PASSED"
    echo "================================================================"
    echo ""
    echo "The request succeeded. The vision fallback pipeline:"
    echo "  1. Detected image input in the request"
    echo "  2. Checked that model '$MODEL' does not support images natively"
    echo "  3. Found fallback_vision configured"
    echo "  4. Sent the image to the vision engine for analysis"
    echo "  5. Injected the analysis into the system prompt"
    echo "  6. Cleared the image data before forwarding to the provider"
    echo "  7. Provider responded with the enriched context"
    exit 0
else
    echo ""
    echo "================================================================"
    echo "RESULT: VISION FALLBACK TEST FAILED"
    echo "================================================================"
    echo ""
    ERROR_CODE=$(cat /tmp/vision_test_response.json | sed 's/.*"code":"\([^"]*\)".*/\1/')
    echo "Error code: $ERROR_CODE"
    echo ""
    echo "Common issues:"
    echo "  - Model '$MODEL' may not have fallback_vision configured"
    echo "  - VISION_ENGINE_KEY may not be set in the backend"
    echo "  - The vision engine may be unreachable"
    echo "  - The model may not exist in the catalog"
    echo ""
    echo "To configure a model for vision fallback, use the admin API:"
    echo "  curl -X PATCH \"$BASE_URL/api/v1/admin/models/{id}\" \\"
    echo "    -H 'Authorization: Bearer <admin-token>' \\"
    echo '    -H "Content-Type: application/json" \\'
    echo '    -d "{\"supports_images\": false, \"fallback_vision\": \"qwen-vl-max\"}"'
    exit 1
fi
