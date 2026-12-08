package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/crypto"
	"github.com/prasanga/ai-gateway/pkg/vision"
)

const (
	// MaxVisionImages caps images per request. Flattening an unbounded number of
	// images into a system prompt would balloon latency and the main model's
	// input cost, so requests above this are rejected up front.
	MaxVisionImages = 8
	// visionConcurrency bounds simultaneous upstream vision calls per request so a
	// single caller cannot saturate the vision engine's rate limit. It is high
	// enough that the common handful of images collapse into a single parallel
	// wave, which is the whole point of the fallback path — each wave adds a full
	// upstream vision latency beyond it.
	visionConcurrency = 8
	// visionCachePrefix namespaces vision-analysis cache keys so they can never
	// collide with response-cache keys in the same Redis instance.
	visionCachePrefix = "vm:v1:"
)

// ErrVisionUnsupported means the model cannot see images and no fallback_vision
// engine is configured on it. This is a user-facing 400: the client sent images
// to a model that was not set up to handle them.
var ErrVisionUnsupported = errors.New("model cannot process images and no vision fallback is available")

// ErrVisionMisconfigured means fallback_vision IS configured on the model but
// the gateway cannot reach it (registry not built, client slug not registered).
// This is an operator/deployment error — return 502 to the client so they retry
// rather than being told their model choice was wrong.
var ErrVisionMisconfigured = errors.New("vision fallback is configured but the engine is not reachable")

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
		return 0, fmt.Errorf("VISION_ENGINE_KEY/URL not set — vision registry is nil: %w", ErrVisionMisconfigured)
	}
	client, ok := visionReg.Get(fallbackVision)
	if !ok && (fallbackVision == "auto" || fallbackVision == "default") {
		client, _, ok = visionReg.Default()
	}
	if !ok {
		return 0, fmt.Errorf("fallback_vision %q is not registered in the vision registry: %w", fallbackVision, ErrVisionMisconfigured)
	}

	analysis := make([]*visionAnalysis, len(req.VisionImages))
	costs := make([]float64, len(req.VisionImages))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(visionConcurrency)
	for i, img := range req.VisionImages {
		i, img := i, img
		g.Go(func() error {
			key := visionCachePrefix + crypto.SHA256Hex(string(img.Data))

			// Cache hit: skip the upstream vision round-trip entirely. This is
			// what closes the gap to native-vision latency on the common re-send
			// path (multi-turn image reuse, retries, identical screenshots).
			if cache := visionReg.Cache(); cache != nil {
				if raw, ok := cache.Get(gctx, key); ok {
					var a visionAnalysis
					if json.Unmarshal([]byte(raw), &a) == nil {
						analysis[i] = &a
						return nil
					}
				}
			}

			resp, err := client.Analyze(gctx, img.Data, "")
			if err != nil {
				return fmt.Errorf("vision analyze (image %d): %w", i, err)
			}
			a := &visionAnalysis{
				OCR: resp.OCR, Caption: resp.Caption, Objects: resp.Objects,
				UIElements: resp.UIElements, Tables: resp.Tables,
			}
			if cache := visionReg.Cache(); cache != nil {
				if a.OCR != "" || a.Caption != "" || len(a.Objects) > 0 || len(a.UIElements) > 0 || len(a.Tables) > 0 {
					if raw, err := json.Marshal(a); err == nil {
						cache.Set(gctx, key, string(raw), visionReg.CacheTTL())
					}
				}
			}
			analysis[i], costs[i] = a, resp.Usage.EstimatedCostUSD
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
	for i, a := range analysis {
		cost += costs[i]
		payload, err := json.MarshalIndent(visionAnalysis{
			OCR: a.OCR, Caption: a.Caption, Objects: a.Objects,
			UIElements: a.UIElements, Tables: a.Tables,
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
