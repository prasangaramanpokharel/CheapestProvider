package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	muleRouterBaseURL = "https://api.mulerouter.ai/vendors/openai/v1/chat/completions"
	defaultModel      = "qwen-vl-max"
)

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string         `json:"role"`
	Content []contentPart  `json:"content"`
}

type contentPart struct {
	Type     string         `json:"type"`
	Text     string         `json:"text,omitempty"`
	ImageURL *imageURLPart  `json:"image_url,omitempty"`
}

type imageURLPart struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type chatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []choice `json:"choices"`
	Usage   usage   `json:"usage"`
}

type choice struct {
	Index        int     `json:"index"`
	FinishReason string  `json:"finish_reason"`
	Message      message `json:"message"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type visionResult struct {
	OCR          string `json:"ocr"`
	Summary      string `json:"summary"`
	Objects      string `json:"objects"`
	UIComponents string `json:"ui_components"`
	Tables       string `json:"tables"`
	Charts       string `json:"charts"`
	Code         string `json:"code"`
	Math         string `json:"math"`
	Warnings     string `json:"warnings"`
	Confidence   int    `json:"confidence"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	apiKey := os.Getenv("QWEN_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "ERROR: QWEN_API_KEY environment variable not set")
		os.Exit(1)
	}

	imgData, err := os.ReadFile("1.png")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: reading 1.png: %v\n", err)
		os.Exit(1)
	}

	model := defaultModel
	if m := os.Getenv("MODEL"); m != "" {
		model = m
	}

	start := time.Now()

	resp, err := sendVisionRequest(ctx, apiKey, model, imgData)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: vision request failed: %v\n", err)
		os.Exit(1)
	}

	latency := time.Since(start)

	printRawJSON(resp)

	modelUsed := resp.Model
	promptTokens := resp.Usage.PromptTokens
	completionTokens := resp.Usage.CompletionTokens
	totalTokens := resp.Usage.TotalTokens
	finishReason := ""
	if len(resp.Choices) > 0 {
		finishReason = resp.Choices[0].FinishReason
	}

	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}

	cost := estimateCost(modelUsed, promptTokens, completionTokens)

	fmt.Println()
	fmt.Println("==========================")
	fmt.Println("Vision Benchmark")
	fmt.Println("==========================")
	fmt.Println()
	fmt.Printf("Model:            %s\n", modelUsed)
	fmt.Printf("Duration:         %v\n", latency.Round(time.Millisecond))
	fmt.Printf("Image Size:       %d bytes (%dx%d)\n", len(imgData), 736, 736)
	fmt.Printf("Prompt Tokens:    %d\n", promptTokens)
	fmt.Printf("Completion Tokens: %d\n", completionTokens)
	fmt.Printf("Total Tokens:     %d\n", totalTokens)
	fmt.Printf("Estimated Cost:   $%.6f\n", cost)
	fmt.Printf("Finish Reason:    %s\n", finishReason)
	fmt.Println()

	result := parseVisionContent(content)

	if result.OCR != "" {
		fmt.Println("OCR:")
		fmt.Println(result.OCR)
		fmt.Println()
	}
	fmt.Println("Summary:")
	fmt.Println(result.Summary)
	fmt.Println()
	fmt.Println("Objects:")
	fmt.Println(result.Objects)
	fmt.Println()
	fmt.Println("UI:")
	fmt.Println(result.UIComponents)
	fmt.Println()
	fmt.Println("Tables:")
	fmt.Println(result.Tables)
	fmt.Println()
	fmt.Println("Warnings:")
	fmt.Println(result.Warnings)
	fmt.Println()
	fmt.Printf("Confidence: %d/100\n", result.Confidence)
	fmt.Println()
	fmt.Println("==========================")
}

func sendVisionRequest(ctx context.Context, apiKey, model string, imgData []byte) (*chatResponse, error) {
	b64 := base64.StdEncoding.EncodeToString(imgData)
	dataURL := "data:image/png;base64," + b64

	systemPrompt := `You are an image analysis engine.

Analyze the image thoroughly.

Return:
- OCR
- Image summary
- Objects detected
- UI components (if present)
- Tables (if present)
- Charts (if present)
- Code (if present)
- Mathematical expressions (if present)
- Any warnings
- Confidence score (0-100)

Be factual.

Do not hallucinate.

If something cannot be determined, explicitly say Unknown.`

	body := chatRequest{
		Model: model,
		Messages: []chatMessage{
			{
				Role: "system",
				Content: []contentPart{
					{Type: "text", Text: systemPrompt},
				},
			},
			{
				Role: "user",
				Content: []contentPart{
					{Type: "text", Text: "Analyze this image completely."},
					{Type: "image_url", ImageURL: &imageURLPart{URL: dataURL, Detail: "high"}},
				},
			},
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, muleRouterBaseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("parse response: %w (body: %s)", err, string(respBody[:min(len(respBody), 500)]))
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response: %s", string(respBody))
	}

	return &chatResp, nil
}

func printRawJSON(resp *chatResponse) {
	b, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Println("Raw Response:")
	fmt.Println(string(b))
}

func estimateCost(model string, promptTokens, completionTokens int) float64 {
	// Qwen-VL-Max pricing (approximate, per 1M tokens in USD)
	var inputPrice, outputPrice float64

	switch model {
	case "qwen-vl-max":
		inputPrice = 0.50
		outputPrice = 2.00
	case "qwen-vl-plus":
		inputPrice = 0.20
		outputPrice = 0.80
	case "qwen3-max":
		inputPrice = 0.50
		outputPrice = 2.00
	default:
		inputPrice = 0.50
		outputPrice = 2.00
	}

	cost := (float64(promptTokens)/1_000_000)*inputPrice +
		(float64(completionTokens)/1_000_000)*outputPrice
	return cost
}

func parseVisionContent(content string) visionResult {
	result := visionResult{
		Summary:      content,
		Objects:      "See summary above",
		UIComponents: "Unknown",
		Tables:       "Unknown",
		Confidence:   0,
	}
	return result
}
