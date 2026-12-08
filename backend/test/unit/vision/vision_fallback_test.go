package vision

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/pipeline"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/vision"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func validTestPNG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func fakeVisionAPI(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		resp := map[string]any{
			"model": "qwen-vl-max",
			"choices": []map[string]any{
				{
					"finish_reason": "stop",
					"message": map[string]any{
						"content": `{"ocr":"Hello World","caption":"A test card","objects":["card","text"],"ui_elements":["button"],"tables":[]}`,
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

func TestApplyVisionFallback_NoImages(t *testing.T) {
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{})
	_, err := pipeline.ApplyVisionFallback(t.Context(), &provider.ChatRequest{}, false, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("expected nil for empty images, got: %v", err)
	}
}

func TestApplyVisionFallback_SupportsImages(t *testing.T) {
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{})
	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: validTestPNG()}},
	}
	_, err := pipeline.ApplyVisionFallback(t.Context(), req, true, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("expected nil when model supports images, got: %v", err)
	}
	if len(req.VisionImages) == 0 {
		t.Fatal("images should not be cleared when model supports images natively")
	}
}

func TestApplyVisionFallback_NoFallbackConfigured(t *testing.T) {
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{})
	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: validTestPNG()}},
	}
	_, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "", reg)
	if err == nil {
		t.Fatal("expected error when no fallback_vision configured")
	}
}

func TestApplyVisionFallback_UnregisteredEngine(t *testing.T) {
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{})
	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: validTestPNG()}},
	}
	_, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "nonexistent", reg)
	if err == nil {
		t.Fatal("expected error for unregistered engine")
	}
}

func TestApplyVisionFallback_Success(t *testing.T) {
	fake := fakeVisionAPI(t)
	t.Cleanup(fake.Close)

	vc := vision.New(fake.URL, "test-key", "qwen-vl-max")
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-max": vc})

	req := &provider.ChatRequest{
		System: "original system prompt",
		VisionImages: []provider.VisionImage{
			{MediaType: "image/png", Data: validTestPNG()},
		},
	}

	_, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("ApplyVisionFallback: %v", err)
	}

	if len(req.VisionImages) != 0 {
		t.Fatal("images should be cleared after fallback")
	}
	if req.System == "" {
		t.Fatal("system prompt should be populated with vision analysis")
	}
	if !strings.Contains(req.System, "Hello World") {
		t.Fatalf("system prompt should contain OCR result: %s", req.System)
	}
	if !strings.Contains(req.System, "A test card") {
		t.Fatalf("system prompt should contain caption: %s", req.System)
	}
	if !strings.Contains(req.System, "original system prompt") {
		t.Fatalf("system prompt should include original content: %s", req.System)
	}
	if !strings.Contains(req.System, "Image 1") {
		t.Fatalf("system prompt should reference Image 1: %s", req.System)
	}
}

func TestApplyVisionFallback_MultipleImages(t *testing.T) {
	fake := fakeVisionAPI(t)
	t.Cleanup(fake.Close)

	vc := vision.New(fake.URL, "test-key", "qwen-vl-max")
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-max": vc})

	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{
			{MediaType: "image/png", Data: validTestPNG()},
			{MediaType: "image/png", Data: validTestPNG()},
		},
	}

	_, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("ApplyVisionFallback: %v", err)
	}

	if !strings.Contains(req.System, "Image 1") || !strings.Contains(req.System, "Image 2") {
		t.Fatalf("both images should be referenced in system prompt: %s", req.System)
	}
}

// TestApplyVisionFallback_CacheHitSkipsUpstream verifies that analyzing the same
// image bytes twice only calls the vision engine once: the first run misses and
// analyzes, the second is served from the content-hash result cache with zero
// upstream latency and zero cost. This is the mechanism that makes fallback
// image processing as fast as native vision on repeat.
func TestApplyVisionFallback_CacheHitSkipsUpstream(t *testing.T) {
	var calls atomic.Int64
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		resp := map[string]any{
			"model": "qwen-vl-max",
			"choices": []map[string]any{
				{
					"finish_reason": "stop",
					"message": map[string]any{
						"content": `{"ocr":"Hello World","caption":"A test card","objects":["card"],"ui_elements":[],"tables":[]}`,
					},
				},
			},
			"usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 50, "total_tokens": 150},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(fake.Close)

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	rdb, err := cache.New(t.Context(), "redis://"+mr.Addr())
	if err != nil {
		t.Fatalf("cache connect: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	rc := cache.NewResponseCache(rdb, slog.Default())

	vc := vision.New(fake.URL, "test-key", "qwen-vl-max")
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-max": vc})
	reg.SetCache(rc, time.Hour)

	img := validTestPNG()

	// First run: miss, one upstream vision call.
	req1 := &provider.ChatRequest{
		System:       "s",
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: img}},
	}
	cost1, err := pipeline.ApplyVisionFallback(t.Context(), req1, false, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("first apply: %v", err)
	}
	if want := int64(1); calls.Load() != want {
		t.Fatalf("first run should hit upstream once, got %d calls", calls.Load())
	}
	if cost1 <= 0 {
		t.Fatalf("first run should record vision cost, got %v", cost1)
	}

	// Second run with identical bytes: pure cache hit, no upstream call, no cost.
	req2 := &provider.ChatRequest{
		System:       "s",
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: img}},
	}
	cost2, err := pipeline.ApplyVisionFallback(t.Context(), req2, false, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("second apply: %v", err)
	}
	if want := int64(1); calls.Load() != want {
		t.Fatalf("cache hit should not call upstream again, got %d calls", calls.Load())
	}
	if cost2 != 0 {
		t.Fatalf("cache hit should have zero vision cost, got %v", cost2)
	}
	if req1.System != req2.System {
		t.Fatalf("cache hit should produce identical system prompt:\n%q\nvs\n%q", req1.System, req2.System)
	}
}

func TestApplyVisionFallback_VisionAPIError(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, `{"error":"vision engine down"}`)
	}))
	t.Cleanup(fake.Close)

	vc := vision.New(fake.URL, "test-key", "qwen-vl-max")
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-max": vc})

	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{
			{MediaType: "image/png", Data: validTestPNG()},
		},
	}

	_, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "qwen-vl-max", reg)
	if err == nil {
		t.Fatal("expected error when vision API returns 500")
	}
}

func TestVisionFallback_HTTPHandler(t *testing.T) {
	fake := fakeVisionAPI(t)
	t.Cleanup(fake.Close)

	vc := vision.New(fake.URL, "test-key", "qwen-vl-max")
	visionReg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-max": vc})

	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		s.VisionRegistry = visionReg
	})

	e.Store.AddModel("text-model", "openai", 1000, 2000)
	e.Store.SetModelVision("text-model", false, "qwen-vl-max")

	userID, access := helpers.RegisterUser(t, e, "vision@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	testImage := base64.StdEncoding.EncodeToString(validTestPNG())

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), map[string]any{
		"model":      "text-model",
		"max_tokens": 128,
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": "What is in this image?"},
					{
						"type": "image",
						"source": map[string]string{
							"type":       "base64",
							"media_type": "image/png",
							"data":       testImage,
						},
					},
				},
			},
		},
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)
	if e.Provider.Calls() != 1 {
		t.Fatalf("provider should be called exactly once, got %d calls", e.Provider.Calls())
	}
}

func TestVisionFallback_HTTPHandler_NativeVision(t *testing.T) {
	e := helpers.NewTestEnv(t)

	e.Store.AddModel("vision-model", "openai", 1000, 2000)
	e.Store.SetModelVision("vision-model", true, "")

	userID, access := helpers.RegisterUser(t, e, "native-vision@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	testImage := base64.StdEncoding.EncodeToString(validTestPNG())

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), map[string]any{
		"model":      "vision-model",
		"max_tokens": 128,
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": "What is in this image?"},
					{
						"type": "image",
						"source": map[string]string{
							"type":       "base64",
							"media_type": "image/png",
							"data":       testImage,
						},
					},
				},
			},
		},
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)
	if e.Provider.Calls() != 1 {
		t.Fatalf("provider should be called exactly once, got %d calls", e.Provider.Calls())
	}
}

func TestVisionFallback_HTTPHandler_NoFallbackError(t *testing.T) {
	fake := fakeVisionAPI(t)
	t.Cleanup(fake.Close)

	// Registry exists but no matching engine for "unregistered-fallback"
	visionReg := pipeline.NewVisionRegistry(map[string]*vision.Client{
		"qwen-vl-max": vision.New(fake.URL, "test-key", "qwen-vl-max"),
	})

	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		s.VisionRegistry = visionReg
	})

	e.Store.AddModel("blind-model", "openai", 1000, 2000)
	e.Store.SetModelVision("blind-model", false, "")

	userID, access := helpers.RegisterUser(t, e, "blind@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	testImage := base64.StdEncoding.EncodeToString(validTestPNG())

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), map[string]any{
		"model":      "blind-model",
		"max_tokens": 128,
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": "What is in this image?"},
					{
						"type": "image",
						"source": map[string]string{
							"type":       "base64",
							"media_type": "image/png",
							"data":       testImage,
						},
					},
				},
			},
		},
	})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
	helpers.AssertErrorCode(t, body, "vision_unsupported")
}

func TestApplyVisionFallback_NilRegistry(t *testing.T) {
	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: validTestPNG()}},
	}
	_, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "qwen-vl-max", nil)
	if !errors.Is(err, pipeline.ErrVisionMisconfigured) {
		t.Fatalf("expected ErrVisionMisconfigured for nil registry, got: %v", err)
	}
	if len(req.VisionImages) == 0 {
		t.Fatal("images must not be silently dropped when no registry is configured")
	}
}

func TestApplyVisionFallback_TooManyImages(t *testing.T) {
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{})
	imgs := make([]provider.VisionImage, pipeline.MaxVisionImages+1)
	for i := range imgs {
		imgs[i] = provider.VisionImage{MediaType: "image/png", Data: validTestPNG()}
	}
	_, err := pipeline.ApplyVisionFallback(t.Context(), &provider.ChatRequest{VisionImages: imgs}, false, "qwen-vl-max", reg)
	if !errors.Is(err, pipeline.ErrTooManyImages) {
		t.Fatalf("expected ErrTooManyImages, got: %v", err)
	}
}

func TestApplyVisionFallback_UnsupportedSentinels(t *testing.T) {
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{})
	img := []provider.VisionImage{{MediaType: "image/png", Data: validTestPNG()}}

	_, err := pipeline.ApplyVisionFallback(t.Context(), &provider.ChatRequest{VisionImages: img}, false, "", reg)
	if !errors.Is(err, pipeline.ErrVisionUnsupported) {
		t.Fatalf("empty fallback_vision should be ErrVisionUnsupported, got: %v", err)
	}

	_, err = pipeline.ApplyVisionFallback(t.Context(), &provider.ChatRequest{VisionImages: img}, false, "nope", reg)
	if !errors.Is(err, pipeline.ErrVisionMisconfigured) {
		t.Fatalf("unregistered engine should be ErrVisionMisconfigured, got: %v", err)
	}
}

func TestApplyVisionFallback_ReturnsCostAndStableOrder(t *testing.T) {
	fake := fakeVisionAPI(t)
	t.Cleanup(fake.Close)

	vc := vision.New(fake.URL, "test-key", "qwen-vl-max")
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{"qwen-vl-max": vc})

	imgs := make([]provider.VisionImage, 4)
	for i := range imgs {
		imgs[i] = provider.VisionImage{MediaType: "image/png", Data: validTestPNG()}
	}
	req := &provider.ChatRequest{VisionImages: imgs}

	cost, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "qwen-vl-max", reg)
	if err != nil {
		t.Fatalf("ApplyVisionFallback: %v", err)
	}
	if cost < 0 {
		t.Fatalf("cost must never be negative, got %v", cost)
	}
	for i := 1; i <= len(imgs); i++ {
		if !strings.Contains(req.System, fmt.Sprintf("Image %d analysis", i)) {
			t.Fatalf("missing Image %d in stable order: %s", i, req.System)
		}
	}
	first := strings.Index(req.System, "Image 1 analysis")
	last := strings.Index(req.System, "Image 4 analysis")
	if first > last {
		t.Fatal("results must stay in input order")
	}
}

func TestApplyVisionFallback_AutoDefaultEngine(t *testing.T) {
	fake := fakeVisionAPI(t)
	t.Cleanup(fake.Close)
	reg := pipeline.NewVisionRegistry(map[string]*vision.Client{
		"qwen-vl-flash": vision.New(fake.URL, "test-key", "qwen3-vl-flash"),
	})
	req := &provider.ChatRequest{
		VisionImages: []provider.VisionImage{{MediaType: "image/png", Data: validTestPNG()}},
	}
	// fallbackVision is "auto"; should auto-default to qwen-vl-flash
	cost, err := pipeline.ApplyVisionFallback(t.Context(), req, false, "auto", reg)
	if err != nil {
		t.Fatalf("expected auto-default vision fallback to succeed, got: %v", err)
	}
	if cost <= 0 {
		t.Fatalf("expected positive cost, got %v", cost)
	}
	if len(req.VisionImages) != 0 {
		t.Fatal("expected VisionImages to be cleared after fallback")
	}
}
