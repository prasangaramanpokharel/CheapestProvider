package retry_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/prasanga/ai-gateway/pkg/retry"
)

// The retry layer re-buffers any body it cannot seek. NewRequest must keep the
// body seekable and its length known, so a large agent payload is held once.
func TestNewRequestBodyIsReplayableWithoutCopy(t *testing.T) {
	const want = `{"a":1}`
	req, err := retry.NewRequest(context.Background(), http.MethodPost, "http://x/y", []byte(want))
	if err != nil {
		t.Fatal(err)
	}
	if req.ContentLength != int64(len(want)) {
		t.Fatalf("ContentLength = %d, want %d", req.ContentLength, len(want))
	}
	if _, ok := req.Body.(io.ReadSeeker); !ok {
		t.Fatalf("body is not seekable: %T", req.Body)
	}
	rr, err := retryablehttp.FromRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		got, err := rr.BodyBytes()
		if err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
		if string(got) != want {
			t.Fatalf("attempt %d: body = %q, want %q", i, got, want)
		}
	}
}
