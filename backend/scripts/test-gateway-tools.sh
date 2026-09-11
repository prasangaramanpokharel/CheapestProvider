#!/usr/bin/env bash
# ==============================================================================
# AI Gateway Comprehensive Tools & Endpoints Verification Script
# Tests Anthropic Messages API, OpenAI Chat Completions, and OpenAI Responses API
# ==============================================================================

set -euo pipefail

# Configuration (defaults to localhost:8080, can override with GATEWAY_URL & API_KEY)
BASE_URL="${GATEWAY_URL:-http://localhost:8080}"
API_KEY="${API_KEY:-sk-gw-test-key}"

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

echo -e "${BLUE}================================================================${NC}"
echo -e "${BLUE}  AI GATEWAY COMPREHENSIVE ENDPOINT & CLIENT VERIFICATION TEST  ${NC}"
echo -e "${BLUE}================================================================${NC}"
echo -e "Target Base URL: ${CYAN}${BASE_URL}${NC}"
echo -e "API Key:         ${CYAN}${API_KEY:0:8}...${API_KEY: -4}${NC}"
echo ""

PASSED=0
FAILED=0

run_test() {
  local title="$1"
  local cmd="$2"
  
  echo -e "${YELLOW}Testing:${NC} ${title}..."
  
  local response
  local http_code
  
  # Execute curl and capture output + http status
  response=$(eval "$cmd" 2>&1) || true
  
  if echo "$response" | grep -q "200 OK\|HTTP/1.1 200\|HTTP/2 200\|\"id\":\|\"choices\":\|\"content\":\|\"output\":"; then
    echo -e "${GREEN}✓ PASS:${NC} ${title}"
    echo -e "${CYAN}Response Preview:${NC} $(echo "$response" | head -n 3 | tr -d '\r')"
    echo ""
    PASSED=$((PASSED + 1))
  else
    echo -e "${RED}✗ FAIL:${NC} ${title}"
    echo -e "${RED}Output:${NC} ${response}"
    echo ""
    FAILED=$((FAILED + 1))
  fi
}

# ------------------------------------------------------------------------------
# 1. Test GET /v1/models (Model Catalog & "auto" Model discovery)
# ------------------------------------------------------------------------------
run_test "GET /v1/models (Model Catalog & auto check)" \
  "curl -s -i -X GET '${BASE_URL}/v1/models' \
    -H 'Authorization: Bearer ${API_KEY}'"

# ------------------------------------------------------------------------------
# 2. Test Anthropic Messages API (Claude Code, Cline, Roo Code)
# ------------------------------------------------------------------------------
run_test "POST /v1/messages (Anthropic Format - model: auto)" \
  "curl -s -i -X POST '${BASE_URL}/v1/messages' \
    -H 'x-api-key: ${API_KEY}' \
    -H 'anthropic-version: 2023-06-01' \
    -H 'content-type: application/json' \
    -d '{
      \"model\": \"auto\",
      \"max_tokens\": 64,
      \"messages\": [{\"role\": \"user\", \"content\": \"Reply with the word SUCCESS\"}]
    }'"

# ------------------------------------------------------------------------------
# 3. Test Anthropic Messages API with Streaming (SSE)
# ------------------------------------------------------------------------------
run_test "POST /v1/messages with stream: true (Claude Code Streaming SSE)" \
  "curl -s -i -X POST '${BASE_URL}/v1/messages' \
    -H 'Authorization: Bearer ${API_KEY}' \
    -H 'anthropic-version: 2023-06-01' \
    -H 'content-type: application/json' \
    -d '{
      \"model\": \"auto\",
      \"max_tokens\": 64,
      \"stream\": true,
      \"messages\": [{\"role\": \"user\", \"content\": \"Count 1 to 3\"}]
    }' | grep 'event:'"

# ------------------------------------------------------------------------------
# 4. Test OpenAI Chat Completions API (Cursor, Kimi Code, OpenCode, Aider, Continue)
# ------------------------------------------------------------------------------
run_test "POST /v1/chat/completions (OpenAI Format - model: auto)" \
  "curl -s -i -X POST '${BASE_URL}/v1/chat/completions' \
    -H 'Authorization: Bearer ${API_KEY}' \
    -H 'content-type: application/json' \
    -d '{
      \"model\": \"auto\",
      \"messages\": [{\"role\": \"user\", \"content\": \"Reply with the word SUCCESS\"}]
    }'"

# ------------------------------------------------------------------------------
# 5. Test OpenAI Chat Completions Streaming (Cursor SSE)
# ------------------------------------------------------------------------------
run_test "POST /v1/chat/completions with stream: true" \
  "curl -s -i -X POST '${BASE_URL}/v1/chat/completions' \
    -H 'Authorization: Bearer ${API_KEY}' \
    -H 'content-type: application/json' \
    -d '{
      \"model\": \"auto\",
      \"stream\": true,
      \"messages\": [{\"role\": \"user\", \"content\": \"Count 1 to 3\"}]
    }' | grep 'data:'"

# ------------------------------------------------------------------------------
# 6. Test OpenAI Responses API (Used by official @openai/codex CLI)
# ------------------------------------------------------------------------------
run_test "POST /v1/responses (Codex CLI Wire Protocol - model: auto)" \
  "curl -s -i -X POST '${BASE_URL}/v1/responses' \
    -H 'Authorization: Bearer ${API_KEY}' \
    -H 'content-type: application/json' \
    -d '{
      \"model\": \"auto\",
      \"input\": \"Reply with the word SUCCESS\"
    }'"

# ------------------------------------------------------------------------------
# 7. Test Function / Tool Calling Support
# ------------------------------------------------------------------------------
run_test "POST /v1/chat/completions with tools definition" \
  "curl -s -i -X POST '${BASE_URL}/v1/chat/completions' \
    -H 'Authorization: Bearer ${API_KEY}' \
    -H 'content-type: application/json' \
    -d '{
      \"model\": \"auto\",
      \"messages\": [{\"role\": \"user\", \"content\": \"What is the weather in Tokyo?\"}],
      \"tools\": [
        {
          \"type\": \"function\",
          \"function\": {
            \"name\": \"get_weather\",
            \"description\": \"Get current weather for a city\",
            \"parameters\": {
              \"type\": \"object\",
              \"properties\": {
                \"location\": {\"type\": \"string\", \"description\": \"City name\"}
              },
              \"required\": [\"location\"]
            }
          }
        }
      ]
    }'"

# ------------------------------------------------------------------------------
# Summary
# ------------------------------------------------------------------------------
echo -e "${BLUE}================================================================${NC}"
echo -e "Tests Completed: ${GREEN}${PASSED} Passed${NC}, ${RED}${FAILED} Failed${NC}"
echo -e "${BLUE}================================================================${NC}"

if [ "$FAILED" -eq 0 ]; then
  echo -e "${GREEN}✓ ALL GATEWAY TOOLS AND ENDPOINTS ARE OPERATIONAL!${NC}"
  exit 0
else
  echo -e "${RED}✗ SOME ENDPOINTS RETURNED ERRORS. Check provider keys and balance.${NC}"
  exit 1
fi
