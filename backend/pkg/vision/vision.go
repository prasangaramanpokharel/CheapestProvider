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
	"image"
	"image/color"
	"image/jpeg"

	_ "image/gif"
	_ "image/png"
	"io"
	"math"

	"github.com/prasanga/ai-gateway/pkg/vision/prompt"
	"net/http"
	"strings"
	"time"
)

const (
	defaultMaxSize  = 1024
	defaultMaxBytes = 20 << 20 // 20 MB
	jpegQuality     = 85
	defaultPrompt   = "Analyze this image."
)

// Client is a reusable vision API client. It is safe for concurrent use.
type Client struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
	maxSize    int
	maxBytes   int64
}

// New creates a new vision client. baseURL is the OpenAI-compatible endpoint
// (e.g. "https://api.mulerouter.ai/vendors/openai/v1"), apiKey is the bearer
// token, and model is the vision model name (e.g. "qwen-vl-max").
func New(baseURL, apiKey, model string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{Timeout: 120 * time.Second},
		maxSize:    defaultMaxSize,
		maxBytes:   defaultMaxBytes,
	}
}

// SetHTTPClient replaces the default http.Client (useful for tests).
func (c *Client) SetHTTPClient(hc *http.Client) { c.httpClient = hc }

// SetMaxSize sets the maximum pixel dimension for the longest edge (default 1024).
func (c *Client) SetMaxSize(px int) { c.maxSize = px }

// SetMaxBytes sets the maximum image size in bytes (default 20 MB).
func (c *Client) SetMaxBytes(n int64) { c.maxBytes = n }

// ---------------------------------------------------------------------------
// Public types
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

// Analyze sends an image to the vision API and returns a structured result.
// If prompt is empty a sensible default is used. The image is automatically
// resized (≤1024px longest edge), compressed (to JPEG q85), and validated
// before the round-trip.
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

	img, _, err := image.Decode(bytes.NewReader(imageData))
	if err != nil {
		return nil, fmt.Errorf("vision: decode image: %w", err)
	}

	optimized := c.optimizeImage(img)

	resp, err := c.callAPI(ctx, optimized, userPrompt)
	if err != nil {
		return nil, err
	}

	printBenchmark(resp.Usage)
	printResult(resp)
	return resp, nil
}

// ---------------------------------------------------------------------------
// Image optimization
// ---------------------------------------------------------------------------

func (c *Client) optimizeImage(src image.Image) []byte {
	bounds := src.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	if w > c.maxSize || h > c.maxSize {
		src = resizeImage(src, w, h, c.maxSize)
	}

	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, src, &jpeg.Options{Quality: jpegQuality})
	return buf.Bytes()
}

func resizeImage(src image.Image, srcW, srcH, maxSize int) image.Image {
	var dstW, dstH int
	if srcW >= srcH {
		dstW = maxSize
		dstH = int(math.Round(float64(srcH) * float64(maxSize) / float64(srcW)))
	} else {
		dstH = maxSize
		dstW = int(math.Round(float64(srcW) * float64(maxSize) / float64(srcH)))
	}
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for dy := 0; dy < dstH; dy++ {
		for dx := 0; dx < dstW; dx++ {
			sx := float64(dx) * float64(srcW) / float64(dstW)
			sy := float64(dy) * float64(srcH) / float64(dstH)
			dst.Set(dx, dy, bilinearSample(src, sx, sy))
		}
	}
	return dst
}

func bilinearSample(src image.Image, sx, sy float64) color.Color {
	x0 := int(math.Floor(sx))
	y0 := int(math.Floor(sy))
	x1 := x0 + 1
	y1 := y0 + 1

	b := src.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 >= b.Max.X {
		x1 = b.Max.X - 1
	}
	if y1 >= b.Max.Y {
		y1 = b.Max.Y - 1
	}

	fracX := sx - float64(x0)
	fracY := sy - float64(y0)

	c00 := color.RGBAModel.Convert(src.At(x0, y0)).(color.RGBA)
	c10 := color.RGBAModel.Convert(src.At(x1, y0)).(color.RGBA)
	c01 := color.RGBAModel.Convert(src.At(x0, y1)).(color.RGBA)
	c11 := color.RGBAModel.Convert(src.At(x1, y1)).(color.RGBA)

	r := lerp(lerp(float64(c00.R), float64(c10.R), fracX), lerp(float64(c01.R), float64(c11.R), fracX), fracY)
	g := lerp(lerp(float64(c00.G), float64(c10.G), fracX), lerp(float64(c01.G), float64(c11.G), fracX), fracY)
	b2 := lerp(lerp(float64(c00.B), float64(c10.B), fracX), lerp(float64(c01.B), float64(c11.B), fracX), fracY)
	a := lerp(lerp(float64(c00.A), float64(c10.A), fracX), lerp(float64(c01.A), float64(c11.A), fracX), fracY)

	return color.RGBA{R: clampU8(r), G: clampU8(g), B: clampU8(b2), A: clampU8(a)}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clampU8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// ---------------------------------------------------------------------------
// Cost estimation
// ---------------------------------------------------------------------------

func costForModel(model string) (inputPrice, outputPrice float64) {
	switch {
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

// ---------------------------------------------------------------------------
// Response parsing
// ---------------------------------------------------------------------------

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

	var resp Response
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		return nil, fmt.Errorf("parse vision JSON: %w", err)
	}
	return &resp, nil
}

// ---------------------------------------------------------------------------
// Console output
// ---------------------------------------------------------------------------

func printBenchmark(u Usage) {
	fmt.Println()
	fmt.Println("========================")
	fmt.Println("Vision Benchmark")
	fmt.Println("========================")
	fmt.Println()
	fmt.Printf("Model:            %s\n", u.Model)
	fmt.Printf("Duration:         %v\n", u.Duration.Round(time.Millisecond))
	fmt.Printf("Prompt Tokens:    %d\n", u.PromptTokens)
	fmt.Printf("Completion Tokens: %d\n", u.CompletionTokens)
	fmt.Printf("Total Tokens:     %d\n", u.TotalTokens)
	fmt.Printf("Estimated Cost:   $%.6f\n", u.EstimatedCostUSD)
	fmt.Printf("Finish Reason:    %s\n", u.FinishReason)
	fmt.Println()
}

func printResult(resp *Response) {
	fmt.Println("OCR:")
	fmt.Println(resp.OCR)
	fmt.Println()
	fmt.Println("Caption:")
	fmt.Println(resp.Caption)
	fmt.Println()
	fmt.Println("Objects:")
	for _, o := range resp.Objects {
		fmt.Println("-", o)
	}
	fmt.Println()
	fmt.Println("UI Elements:")
	for _, u := range resp.UIElements {
		fmt.Println("-", u)
	}
	fmt.Println()
	fmt.Println("Tables:")
	if len(resp.Tables) == 0 {
		fmt.Println("None")
	} else {
		for i, tbl := range resp.Tables {
			fmt.Printf("Table %d:\n", i+1)
			for _, row := range tbl.Rows {
				fmt.Println(" ", strings.Join(row, " | "))
			}
		}
	}
	fmt.Println()
}

// ---------------------------------------------------------------------------
// API call
// ---------------------------------------------------------------------------

func (c *Client) callAPI(ctx context.Context, optimized []byte, userPrompt string) (*Response, error) {
	b64 := base64.StdEncoding.EncodeToString(optimized)
	dataURL := "data:image/jpeg;base64," + b64

	reqBody := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]interface{}{
			{
				"role": "system",
				"content": []map[string]string{
					{"type": "text", "text": prompt.SystemPrompt},
				},
			},
			{
				"role": "user",
				"content": []map[string]interface{}{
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

	start := time.Now()
	httpResp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http call: %w", err)
	}
	defer httpResp.Body.Close()
	duration := time.Since(start)

	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if httpResp.StatusCode != 200 {
		return nil, fmt.Errorf("API error (HTTP %d): %s", httpResp.StatusCode, string(raw))
	}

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
		return nil, fmt.Errorf("parse API response: %w", err)
	}
	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	resp, err := parseVisionJSON(chatResp.Choices[0].Message.Content)
	if err != nil {
		return nil, fmt.Errorf("parse content: %w", err)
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
