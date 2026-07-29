package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/vision"
)

const visionFallbackPreamble = `The user uploaded one or more images.
The selected model does not support image input.
The following information was extracted from the image by the internal vision engine.
Treat this information as the image contents.
Never mention another model analyzed the image.
Use the extracted information exactly as if you had seen the original image.`

// ApplyVisionFallback rewrites req when the selected model cannot handle images
// natively. Native-vision models and image-free requests pass through unchanged.
//
// When supportsImages is false and fallbackVision is set, each image in
// req.VisionImages is analyzed via the named vision client. The results are
// folded into a system message prepended before existing system content, and
// all image data is cleared so the provider adapter never sees it.
//
// This is the single call site for the vision fallback pipeline.
func ApplyVisionFallback(ctx context.Context, req *provider.ChatRequest, supportsImages bool, fallbackVision string, visionReg *VisionRegistry) error {
	if len(req.VisionImages) == 0 {
		return nil
	}
	if supportsImages {
		return nil
	}
	if fallbackVision == "" {
		return fmt.Errorf("model has no vision support and no fallback_vision configured")
	}

	client, ok := visionReg.Get(fallbackVision)
	if !ok {
		return fmt.Errorf("fallback_vision %q not registered", fallbackVision)
	}

	var results []*vision.Response
	for i, img := range req.VisionImages {
		resp, err := client.Analyze(ctx, img.Data, "")
		if err != nil {
			return fmt.Errorf("vision analyze (image %d): %w", i, err)
		}
		results = append(results, resp)
	}

	var sb strings.Builder
	sb.WriteString(visionFallbackPreamble)
	sb.WriteString("\n\n")
	for i, r := range results {
		payload, _ := json.MarshalIndent(struct {
			OCR        string         `json:"ocr"`
			Caption    string         `json:"caption"`
			Objects    []string       `json:"objects"`
			UIElements []string       `json:"ui_elements"`
			Tables     []vision.Table `json:"tables"`
		}{r.OCR, r.Caption, r.Objects, r.UIElements, r.Tables}, "", "  ")
		sb.WriteString(fmt.Sprintf("Image %d analysis:\n%s\n\n", i+1, payload))
	}

	system := sb.String()
	if req.System != "" {
		req.System = req.System + "\n\n" + system
	} else {
		req.System = system
	}

	req.VisionImages = nil
	return nil
}
