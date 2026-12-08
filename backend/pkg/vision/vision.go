// Package vision provides a reusable client for image analysis via
// OpenAI-compatible vision APIs. It optimizes images before sending:
// resizing to at most 1024px on the longest edge, converting to JPEG,
// rejecting files over 20 MB. No gateway, provider, or routing logic.
package vision

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/pkg/httpx"
	"github.com/prasanga/ai-gateway/pkg/vision/prompt"
)

const (
	defaultPrompt  = "Analyze this image."
	maxErrBodyRead = 512
	// maxBodyRead caps a success response. Without it a misbehaving upstream can
	// make a single call allocate without bound.
	maxBodyRead = 10 << 20
)

// Client is a reusable vision API client. Setters must be called during
// construction, before the client is shared across goroutines; concurrent
// calls to Analyze are safe once configuration is complete.
type Client struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
	maxSize    int
	maxBytes   int64
	maxPixels  int
}

// New creates a new vision client. baseURL is the OpenAI-compatible endpoint
// (e.g. "https://api.mulerouter.ai/vendors/openai/v1"), apiKey is the bearer
// token, and model is the vision model name (e.g. "qwen-vl-max").
func New(baseURL, apiKey, model string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{Timeout: 120 * time.Second, Transport: httpx.PooledTransport()},
		maxSize:    defaultMaxSize,
		maxBytes:   defaultMaxBytes,
		maxPixels:  defaultMaxPixels,
	}
}

// SetHTTPClient replaces the default http.Client (useful for tests).
func (c *Client) SetHTTPClient(hc *http.Client) { c.httpClient = hc }

// SetMaxSize sets the maximum pixel dimension for the longest edge (default 1024).
func (c *Client) SetMaxSize(px int) { c.maxSize = px }

// SetMaxBytes sets the maximum encoded image size in bytes (default 20 MB).
func (c *Client) SetMaxBytes(n int64) { c.maxBytes = n }

// SetMaxPixels sets the maximum decoded width*height budget (default 50M).
func (c *Client) SetMaxPixels(n int) { c.maxPixels = n }

// Response holds the structured result of a vision analysis.
type Response struct {
	OCR        string   `json:"ocr"`
	Caption    string   `json:"caption"`
	Objects    []string `json:"objects"`
	UIElements []string `json:"ui_elements"`
	Tables     []Table  `json:"tables"`
	Usage      Usage    `json:"-"`
}

// Table represents a detected table with rows of cell values.
type Table struct {
	Rows [][]string `json:"rows"`
}

// Usage holds token and cost metadata for one request.
type Usage struct {
	Model            string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	EstimatedCostUSD float64
	Duration         time.Duration
	FinishReason     string
}

// Analyze sends an image to the vision API and returns a structured result.
// If userPrompt is empty a sensible default is used. The image is resized
// (≤1024px longest edge), compressed to JPEG, and validated before the
// round-trip.
func (c *Client) Analyze(ctx context.Context, imageData []byte, userPrompt string) (*Response, error) {
	if len(imageData) == 0 {
		return nil, fmt.Errorf("vision: empty image")
	}
	if int64(len(imageData)) > c.maxBytes {
		return nil, fmt.Errorf("vision: image too large (%d bytes, max %d)", len(imageData), c.maxBytes)
	}
	if userPrompt == "" {
		userPrompt = defaultPrompt
	}

	optimized, err := c.optimizeImage(imageData)
	if err != nil {
		return nil, fmt.Errorf("vision: optimize image: %w", err)
	}
	return c.callAPI(ctx, optimized, userPrompt)
}

func costForModel(model string) (inputPrice, outputPrice float64) {
	switch {
	case strings.Contains(model, ":free"):
		return 0.0, 0.0
	case strings.Contains(model, "vl-max"):
		return 0.50, 2.00
	case strings.Contains(model, "vl-plus"):
		return 0.20, 0.80
	case strings.Contains(model, "vl-flash"):
		return 0.15, 0.60
	default:
		return 0.50, 2.00
	}
}

func parseVisionJSON(raw string) (*Response, error) {
	content := raw

	if idx := strings.Index(raw, "```json"); idx >= 0 {
		end := strings.Index(raw[idx+7:], "```")
		if end >= 0 {
			content = raw[idx+7 : idx+7+end]
		}
	} else if idx := strings.Index(raw, "```"); idx >= 0 {
		end := strings.Index(raw[idx+3:], "```")
		if end >= 0 {
			content = raw[idx+3 : idx+3+end]
		}
	}

	content = strings.TrimSpace(content)

	resp := Response{
		Objects:    []string{},
		UIElements: []string{},
		Tables:     []Table{},
	}
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		start := strings.Index(content, "{")
		end := strings.LastIndex(content, "}")
		if start >= 0 && end > start {
			if jsonErr := json.Unmarshal([]byte(content[start:end+1]), &resp); jsonErr == nil {
				return &resp, nil
			}
		}
		// Graceful fallback: preserve extracted text as caption instead of erroring
		resp.Caption = content
		return &resp, nil
	}
	return &resp, nil
}

func (c *Client) callAPI(ctx context.Context, optimized []byte, userPrompt string) (*Response, error) {
	dataURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(optimized)

	candidateModels := []string{c.model}
	if strings.Contains(c.model, "nemotron") || strings.Contains(c.model, "qwen") {
		candidateModels = append(candidateModels, "inclusionai/ling-3.2-flash:free", "particle-ai/particle-1:free")
	}

	var lastErr error
	for _, modelName := range candidateModels {
		reqBody := map[string]any{
			"model": modelName,
			"messages": []map[string]any{
				{
					"role":    "system",
					"content": prompt.SystemPrompt,
				},
				{
					"role": "user",
					"content": []map[string]any{
						{"type": "text", "text": userPrompt},
						{"type": "image_url", "image_url": map[string]string{"url": dataURL, "detail": "low"}},
					},
				},
			},
			"max_tokens": 2048,
		}

		payload, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}

		endpoint := c.baseURL + "/chat/completions"
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("HTTP-Referer", "https://aigateway.com")
		req.Header.Set("X-Title", "AI Gateway")

		start := time.Now()
		httpResp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("http call: %w", err)
			continue
		}

		if httpResp.StatusCode != http.StatusOK {
			snippet, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrBodyRead))
			httpResp.Body.Close()
			lastErr = fmt.Errorf("api error (HTTP %d): %q", httpResp.StatusCode, string(snippet))
			continue
		}

		raw, err := io.ReadAll(io.LimitReader(httpResp.Body, maxBodyRead))
		httpResp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read response: %w", err)
			continue
		}

		duration := time.Since(start)

		var chatResp struct {
			Model   string `json:"model"`
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
				TotalTokens      int `json:"total_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(raw, &chatResp); err != nil {
			lastErr = fmt.Errorf("parse API response: %w", err)
			continue
		}
		if len(chatResp.Choices) == 0 {
			lastErr = fmt.Errorf("no choices in response")
			continue
		}

		resp, err := parseVisionJSON(chatResp.Choices[0].Message.Content)
		if err != nil {
			lastErr = fmt.Errorf("parse content: %w", err)
			continue
		}

		inPrice, outPrice := costForModel(chatResp.Model)
		cost := (float64(chatResp.Usage.PromptTokens)/1_000_000)*inPrice +
			(float64(chatResp.Usage.CompletionTokens)/1_000_000)*outPrice

		resp.Usage = Usage{
			Model:            chatResp.Model,
			PromptTokens:     chatResp.Usage.PromptTokens,
			CompletionTokens: chatResp.Usage.CompletionTokens,
			TotalTokens:      chatResp.Usage.TotalTokens,
			EstimatedCostUSD: cost,
			Duration:         duration,
			FinishReason:     chatResp.Choices[0].FinishReason,
		}
		return resp, nil
	}

	return nil, lastErr
}
