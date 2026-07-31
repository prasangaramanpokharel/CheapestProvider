package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/vision"
)

const (
	// MaxVisionImages caps images per request. Each one is a full upstream vision
	// call we pay for, so an unbounded count is both a latency and a cost risk.
	MaxVisionImages = 8
	// visionConcurrency bounds simultaneous upstream vision calls per request so a
	// single caller cannot saturate the vision engine's rate limit.
	visionConcurrency = 4
)

// ErrVisionUnsupported means the model cannot see images and no usable fallback
// engine exists. The request is unanswerable as sent — callers must surface a
// 4xx, never drop the images and answer anyway.
var ErrVisionUnsupported = errors.New("model cannot process images and no vision fallback is available")

// ErrTooManyImages means the request exceeds MaxVisionImages.
var ErrTooManyImages = errors.New("too many images in request")

const visionFallbackPreamble = `The user uploaded one or more images.
The selected model does not support image input.
The following information was extracted from the image by the internal vision engine.
Treat this information as the image contents.
Never mention another model analyzed the image.
Use the extracted information exactly as if you had seen the original image.`

type visionAnalysis struct {
	OCR        string         `json:"ocr"`
	Caption    string         `json:"caption"`
	Objects    []string       `json:"objects"`
	UIElements []string       `json:"ui_elements"`
	Tables     []vision.Table `json:"tables"`
}

// ApplyVisionFallback rewrites req when the selected model cannot handle images
// natively. Native-vision models and image-free requests pass through unchanged.
//
// Otherwise every image in req.VisionImages is analyzed concurrently via the
// named vision client, the results are folded into a system message prepended
// before existing system content, and all image data is cleared so the provider
// adapter never sees it.
//
// It returns the summed upstream USD cost of the vision calls it made (0 when it
// passed through). A nil registry, an empty fallback name, or an unregistered
// engine all yield ErrVisionUnsupported rather than silently dropping images.
func ApplyVisionFallback(ctx context.Context, req *provider.ChatRequest, supportsImages bool, fallbackVision string, visionReg *VisionRegistry) (float64, error) {
	if len(req.VisionImages) == 0 || supportsImages {
		return 0, nil
	}
	if len(req.VisionImages) > MaxVisionImages {
		return 0, fmt.Errorf("%w: %d images, limit is %d", ErrTooManyImages, len(req.VisionImages), MaxVisionImages)
	}
	if fallbackVision == "" {
		return 0, fmt.Errorf("no fallback_vision configured for this model: %w", ErrVisionUnsupported)
	}
	if visionReg == nil {
		return 0, fmt.Errorf("no vision engine registry configured: %w", ErrVisionUnsupported)
	}
	client, ok := visionReg.Get(fallbackVision)
	if !ok {
		return 0, fmt.Errorf("fallback_vision %q is not registered: %w", fallbackVision, ErrVisionUnsupported)
	}

	results := make([]*vision.Response, len(req.VisionImages))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(visionConcurrency)
	for i, img := range req.VisionImages {
		g.Go(func() error {
			resp, err := client.Analyze(gctx, img.Data, "")
			if err != nil {
				return fmt.Errorf("vision analyze (image %d): %w", i, err)
			}
			results[i] = resp
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return 0, err
	}

	var cost float64
	var sb strings.Builder
	sb.WriteString(visionFallbackPreamble)
	sb.WriteString("\n\n")
	for i, r := range results {
		cost += r.Usage.EstimatedCostUSD
		payload, err := json.MarshalIndent(visionAnalysis{
			OCR: r.OCR, Caption: r.Caption, Objects: r.Objects,
			UIElements: r.UIElements, Tables: r.Tables,
		}, "", "  ")
		if err != nil {
			return 0, fmt.Errorf("encode vision analysis (image %d): %w", i, err)
		}
		fmt.Fprintf(&sb, "Image %d analysis:\n%s\n\n", i+1, payload)
	}

	system := sb.String()
	if req.System != "" {
		system = req.System + "\n\n" + system
	}
	req.System = system
	req.VisionImages = nil
	return cost, nil
}
