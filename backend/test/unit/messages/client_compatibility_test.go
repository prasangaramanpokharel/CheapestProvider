package messages_test

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/pipeline"
	"github.com/prasanga/ai-gateway/pkg/vision"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func fakeVisionAPI(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		resp := map[string]any{
			"model": "qwen-vl-flash",
			"choices": []map[string]any{
				{
					"finish_reason": "stop",
					"message": map[string]any{
						"content": `{"ocr":"Architecture Diagram text","caption":"Gateway Diagram","objects":["box","arrow"],"ui_elements":[],"tables":[]}`,
					},
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     100,
				"completion_tokens": 50,
				"total_tokens":      150,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
}

// 1x1 valid PNG image for vision testing.
var samplePNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

// -----------------------------------------------------------------------------
// 1. Kimi Code Compatibility Tests
// -----------------------------------------------------------------------------
func TestClientCompat_KimiCode(t *testing.T) {
	e := helpers.NewTestEnv(t)
	e.Store.AddModel("deepseek-chat", "openai", 100, 200)

	userID, access := helpers.RegisterUser(t, e, "kimi@test.local", "password123")
	apiKey := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 50.0)

	// 1.1 Kimi Anthropic wire format: POST /v1/messages with tools
	t.Run("AnthropicMessages_ToolsAndFlow", func(t *testing.T) {
		body := map[string]any{
			"model":      "deepseek-chat",
			"max_tokens": 512,
			"system":     "You are Kimi Code agent.",
			"tools": []map[string]any{
				{
					"name":        "read_file",
					"description": "Read file contents",
					"input_schema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"path": map[string]string{"type": "string"},
						},
						"required": []string{"path"},
					},
				},
			},
			"messages": []map[string]any{
				{"role": "user", "content": "Check the README.md file"},
			},
		}

		status, resBody := helpers.Do(t, http.MethodPost, e.URL("/v1/messages"), helpers.APIKey(apiKey), body)
		helpers.AssertStatus(t, http.StatusOK, status, resBody)

		var out struct {
			Role    string `json:"role"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			Usage struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
		}
		helpers.Decode(t, resBody, &out)
		if out.Role != "assistant" {
			t.Fatalf("expected role assistant, got %q", out.Role)
		}
		if len(out.Content) == 0 {
			t.Fatal("expected non-empty content blocks")
		}
	})

	// 1.2 Kimi OpenAI wire format: POST /v1/chat/completions
	t.Run("OpenAIChatCompletions_Streaming", func(t *testing.T) {
		body := map[string]any{
			"model":    "deepseek-chat",
			"stream":   true,
			"messages": []map[string]any{{"role": "user", "content": "Hello Kimi"}},
		}

		req, err := http.NewRequest(http.MethodPost, e.URL("/v1/chat/completions"), bytes.NewReader(mustJSON(body)))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		scanner := bufio.NewScanner(resp.Body)
		sawDone := false
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: [DONE]") {
				sawDone = true
			}
		}
		if !sawDone {
			t.Fatal("expected SSE stream to end with [DONE]")
		}
	})
}

// -----------------------------------------------------------------------------
// 2. OpenAI Codex CLI Compatibility Tests (/v1/responses)
// -----------------------------------------------------------------------------
func TestClientCompat_CodexCLI(t *testing.T) {
	e := helpers.NewTestEnv(t)
	e.Store.AddModel("gpt-4o-mini", "openai", 150, 600)
	e.Store.SetModelVision("gpt-4o-mini", true, "")

	userID, access := helpers.RegisterUser(t, e, "codex@test.local", "password123")
	apiKey := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 50.0)

	// 2.1 Codex Non-Streaming Response
	t.Run("Responses_NonStreaming", func(t *testing.T) {
		body := map[string]any{
			"model":        "gpt-4o-mini",
			"instructions": "You are Codex CLI.",
			"input": []map[string]any{
				{
					"type": "message",
					"role": "user",
					"content": []map[string]any{
						{"type": "input_text", "text": "What is 2+2?"},
					},
				},
			},
		}

		status, resBody := helpers.Do(t, http.MethodPost, e.URL("/v1/responses"), helpers.Bearer(apiKey), body)
		helpers.AssertStatus(t, http.StatusOK, status, resBody)

		var out struct {
			ID     string `json:"id"`
			Status string `json:"status"`
			Output []struct {
				Type    string `json:"type"`
				Role    string `json:"role"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"output"`
		}
		helpers.Decode(t, resBody, &out)
		if out.Status != "completed" {
			t.Fatalf("expected status completed, got %q", out.Status)
		}
		if len(out.Output) == 0 {
			t.Fatal("expected non-empty output items")
		}
	})

	// 2.2 Codex Streaming Response (SSE sequence_number protocol)
	t.Run("Responses_StreamingProtocol", func(t *testing.T) {
		body := map[string]any{
			"model":  "gpt-4o-mini",
			"stream": true,
			"input":  "List 3 fruits",
		}

		req, err := http.NewRequest(http.MethodPost, e.URL("/v1/responses"), bytes.NewReader(mustJSON(body)))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		scanner := bufio.NewScanner(resp.Body)
		eventTypes := make(map[string]bool)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "event: ") {
				eventTypes[strings.TrimPrefix(line, "event: ")] = true
			}
		}

		if !eventTypes["response.created"] {
			t.Fatal("missing response.created event in Codex stream")
		}
		if !eventTypes["response.completed"] {
			t.Fatal("missing response.completed event in Codex stream")
		}
	})

	// 2.3 Codex Images in Input Parts
	t.Run("Responses_VisionImageInput", func(t *testing.T) {
		b64Img := base64.StdEncoding.EncodeToString(samplePNG)
		dataURL := "data:image/png;base64," + b64Img

		body := map[string]any{
			"model": "gpt-4o-mini",
			"input": []map[string]any{
				{
					"type": "message",
					"role": "user",
					"content": []map[string]any{
						{"type": "input_text", "text": "Describe this image"},
						{"type": "input_image", "image_url": dataURL},
					},
				},
			},
		}

		status, resBody := helpers.Do(t, http.MethodPost, e.URL("/v1/responses"), helpers.Bearer(apiKey), body)
		helpers.AssertStatus(t, http.StatusOK, status, resBody)
	})
}

// -----------------------------------------------------------------------------
// 3. Cursor IDE Compatibility Tests
// -----------------------------------------------------------------------------
func TestClientCompat_CursorIDE(t *testing.T) {
	e := helpers.NewTestEnv(t)
	e.Store.AddModel("claude-3-5-sonnet", "anthropic", 300, 1500)
	e.Store.AddModel("gpt-4o", "openai", 250, 1000)

	userID, access := helpers.RegisterUser(t, e, "cursor@test.local", "password123")
	apiKey := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100.0)

	// 3.1 Cursor Model Catalog Discovery: GET /v1/models
	t.Run("ModelDiscovery", func(t *testing.T) {
		status, body := helpers.Do(t, http.MethodGet, e.URL("/v1/models"), helpers.Bearer(apiKey), nil)
		helpers.AssertStatus(t, http.StatusOK, status, body)

		var res struct {
			Object string `json:"object"`
			Data   []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		helpers.Decode(t, body, &res)
		if res.Object != "list" {
			t.Fatalf("expected object 'list', got %q", res.Object)
		}
		if len(res.Data) < 2 {
			t.Fatalf("expected at least 2 models, got %d", len(res.Data))
		}
	})

	// 3.2 Cursor Single Model Lookup: GET /v1/models/{id}
	t.Run("SingleModelLookup", func(t *testing.T) {
		status, body := helpers.Do(t, http.MethodGet, e.URL("/v1/models/gpt-4o"), helpers.Bearer(apiKey), nil)
		helpers.AssertStatus(t, http.StatusOK, status, body)

		var model struct {
			ID string `json:"id"`
		}
		helpers.Decode(t, body, &model)
		if model.ID != "gpt-4o" {
			t.Fatalf("expected model gpt-4o, got %q", model.ID)
		}
	})

	// 3.3 Cursor Chat Completions with Multi-turn and Tool Calls
	t.Run("MultiTurn_ToolCalls", func(t *testing.T) {
		body := map[string]any{
			"model": "gpt-4o",
			"tools": []map[string]any{
				{
					"type": "function",
					"function": map[string]any{
						"name":        "search_codebase",
						"description": "Search code files",
						"parameters": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"query": map[string]string{"type": "string"},
							},
							"required": []string{"query"},
						},
					},
				},
			},
			"messages": []map[string]any{
				{"role": "user", "content": "Where is the router defined?"},
				{
					"role": "assistant",
					"tool_calls": []map[string]any{
						{
							"id":   "call_search_1",
							"type": "function",
							"function": map[string]any{
								"name":      "search_codebase",
								"arguments": `{"query":"router"}`,
							},
						},
					},
				},
				{
					"role":         "tool",
					"tool_call_id": "call_search_1",
					"content":      "router.go: line 42",
				},
			},
		}

		status, resBody := helpers.Do(t, http.MethodPost, e.URL("/v1/chat/completions"), helpers.Bearer(apiKey), body)
		helpers.AssertStatus(t, http.StatusOK, status, resBody)

		var out struct {
			Choices []struct {
				Message struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		helpers.Decode(t, resBody, &out)
		if len(out.Choices) == 0 {
			t.Fatal("expected at least one choice in response")
		}
	})
}

// -----------------------------------------------------------------------------
// 4. OpenCode / Claude Code / Cline Compatibility Tests
// -----------------------------------------------------------------------------
func TestClientCompat_OpenCodeAndClaudeCode(t *testing.T) {
	fakeEngine := fakeVisionAPI(t)
	defer fakeEngine.Close()

	vc := vision.New(fakeEngine.URL, "test-key", "qwen-vl-flash")
	vReg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-flash": vc})

	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		s.VisionRegistry = vReg
	})

	// Text-only model with fallback_vision configured
	e.Store.AddModel("deepseek-coder", "openai", 100, 200)
	e.Store.SetModelVision("deepseek-coder", false, "qwen-vl-flash")

	userID, access := helpers.RegisterUser(t, e, "opencode@test.local", "password123")
	apiKey := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100.0)

	// 4.1 Claude Code Message with Inlined Image Fallback
	t.Run("VisionFallback_InlinedImage", func(t *testing.T) {
		b64Img := base64.StdEncoding.EncodeToString(samplePNG)

		body := map[string]any{
			"model":      "deepseek-coder",
			"max_tokens": 256,
			"messages": []map[string]any{
				{
					"role": "user",
					"content": []map[string]any{
						{"type": "text", "text": "Explain this architecture diagram"},
						{
							"type": "image",
							"source": map[string]string{
								"type":       "base64",
								"media_type": "image/png",
								"data":       b64Img,
							},
						},
					},
				},
			},
		}

		status, resBody := helpers.Do(t, http.MethodPost, e.URL("/v1/messages"), helpers.APIKey(apiKey), body)
		helpers.AssertStatus(t, http.StatusOK, status, resBody)

		var out struct {
			Role    string `json:"role"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		}
		helpers.Decode(t, resBody, &out)
		if out.Role != "assistant" {
			t.Fatalf("expected role assistant, got %q", out.Role)
		}
	})

	// 4.2 Streaming Anthropic SSE Event Sequence
	t.Run("AnthropicSSEStream_FullLifecycle", func(t *testing.T) {
		body := map[string]any{
			"model":      "deepseek-coder",
			"max_tokens": 128,
			"stream":     true,
			"messages": []map[string]any{
				{"role": "user", "content": "Ping"},
			},
		}

		req, err := http.NewRequest(http.MethodPost, e.URL("/v1/messages"), bytes.NewReader(mustJSON(body)))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		scanner := bufio.NewScanner(resp.Body)
		events := make(map[string]bool)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "event: ") {
				events[strings.TrimPrefix(line, "event: ")] = true
			}
		}

		if !events["message_start"] {
			t.Fatal("missing message_start event")
		}
		if !events["content_block_start"] {
			t.Fatal("missing content_block_start event")
		}
		if !events["content_block_delta"] {
			t.Fatal("missing content_block_delta event")
		}
		if !events["message_stop"] {
			t.Fatal("missing message_stop event")
		}
	})

	// 4.3 Prompt Caching & Thinking in Non-streaming Responses
	t.Run("Anthropic_CacheAndReasoningTelemetry", func(t *testing.T) {
		body := map[string]any{
			"model":      "deepseek-coder",
			"max_tokens": 128,
			"messages": []map[string]any{
				{"role": "user", "content": "How does prompt caching work?"},
			},
		}

		status, resBody := helpers.Do(t, http.MethodPost, e.URL("/v1/messages"), helpers.APIKey(apiKey), body)
		helpers.AssertStatus(t, http.StatusOK, status, resBody)

		var out struct {
			Usage struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
		}
		helpers.Decode(t, resBody, &out)
		if out.Usage.InputTokens <= 0 {
			t.Fatal("expected positive input_tokens")
		}
	})
}
