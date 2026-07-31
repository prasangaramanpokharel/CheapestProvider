// Package retry provides an HTTP client with automatic backoff+jitter retries
// for transient failures (connection errors, 429, and 5xx).
package retry

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// NewRequest builds a POST whose body the retry layer can replay without
// buffering it a second time. http.NewRequest hides a plain reader behind a
// nopCloser that retryablehttp cannot seek, so it re-reads the whole body; a
// ReadCloser is stored unwrapped and its Seek survives. ContentLength is set
// explicitly, since http.NewRequest only infers it for its own known types.
func NewRequest(ctx context.Context, method, url string, body []byte) (*http.Request, error) {
	r, err := http.NewRequestWithContext(ctx, method, url, seekableBody{bytes.NewReader(body)})
	if err != nil {
		return nil, err
	}
	r.ContentLength = int64(len(body))
	return r, nil
}

type seekableBody struct{ *bytes.Reader }

func (seekableBody) Close() error { return nil }

// Options configures a retrying client. Zero values fall back to sane defaults.
type Options struct {
	MaxRetries int
	MinWait    time.Duration
	MaxWait    time.Duration
	Timeout    time.Duration     // overall per-call deadline across all retries; 0 = 30s
	Transport  http.RoundTripper // outbound transport; nil = retryablehttp default
	Logger     *slog.Logger
}

// NewClient returns a standard *http.Client that retries transient failures.
func NewClient(o Options) *http.Client {
	c := retryablehttp.NewClient()
	c.RetryMax = or(o.MaxRetries, 3)
	c.RetryWaitMin = orDur(o.MinWait, 200*time.Millisecond)
	c.RetryWaitMax = orDur(o.MaxWait, 3*time.Second)
	c.Logger = nil
	if o.Transport != nil {
		c.HTTPClient.Transport = o.Transport
	}
	if o.Logger != nil {
		c.Logger = slogAdapter{o.Logger}
	}
	std := c.StandardClient()
	std.Timeout = orDur(o.Timeout, 30*time.Second)
	return std
}

func or(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func orDur(v, def time.Duration) time.Duration {
	if v > 0 {
		return v
	}
	return def
}

// slogAdapter bridges retryablehttp's leveled logger onto slog at debug level.
type slogAdapter struct{ l *slog.Logger }

func (s slogAdapter) Error(msg string, kv ...any) { s.l.Error(msg, kv...) }
func (s slogAdapter) Warn(msg string, kv ...any)  { s.l.Warn(msg, kv...) }
func (s slogAdapter) Info(msg string, kv ...any)  { s.l.Debug(msg, kv...) }
func (s slogAdapter) Debug(msg string, kv ...any) { s.l.Debug(msg, kv...) }
