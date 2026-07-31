package retry_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/prasanga/ai-gateway/pkg/retry"
)

// oldRequest is how the provider adapter built its request before retry.NewRequest:
// http.NewRequest hides the reader behind a non-seekable wrapper, so the retry
// layer re-reads the whole body into a second buffer.
func oldRequest(ctx context.Context, url string, body []byte) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
}

// payload approximates a marshalled chat request. Agent CLIs send large system
// prompts and tool schemas, so the body is the dominant per-request allocation.
func payload(kb int) []byte {
	b := make([]byte, kb*1024)
	for i := range b {
		b[i] = 'x'
	}
	return b
}

// BenchmarkUpstreamBody measures building the request plus the retry layer's
// conversion of it — the full cost paid on every upstream call.
func BenchmarkUpstreamBody(b *testing.B) {
	ctx := context.Background()
	for _, kb := range []int{4, 64, 512} {
		body := payload(kb)
		b.Run(fmt.Sprintf("old/%dKB", kb), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r, err := oldRequest(ctx, "http://x/y", body)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := retryablehttp.FromRequest(r); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("new/%dKB", kb), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r, err := retry.NewRequest(ctx, http.MethodPost, "http://x/y", body)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := retryablehttp.FromRequest(r); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
