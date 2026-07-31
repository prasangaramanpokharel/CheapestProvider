// Response cache: exact-match caching of provider responses keyed by the
// canonical request. Backed by Redis; all operations are best-effort so a
// Redis outage degrades to "no cache" rather than failing the request.
package cache

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/crypto"
)

// ResponseCache wraps a Redis client with request-keyed get/set. All operations
// are best-effort: a Redis error degrades to a cache miss, never a request error.
type ResponseCache struct {
	rdb    *Client
	logger *slog.Logger
}

// NewResponseCache builds a response cache over the given Redis client.
func NewResponseCache(rdb *Client, logger *slog.Logger) *ResponseCache {
	return &ResponseCache{rdb: rdb, logger: logger}
}

// Get returns the cached value for key, or ("", false) on miss or any error. A
// normal miss (redis.Nil) is silent; only genuine backend errors are logged, so
// a Redis outage is visible in logs and cannot hide behind ordinary misses.
func (c *ResponseCache) Get(ctx context.Context, key string) (string, bool) {
	if c == nil || c.rdb == nil {
		return "", false
	}
	v, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) && c.logger != nil {
			c.logger.Warn("response cache get failed", "key", key, "error", err)
		}
		return "", false
	}
	return v, true
}

// Set stores val under key with the given TTL. Errors are logged and ignored.
func (c *ResponseCache) Set(ctx context.Context, key, val string, ttl time.Duration) {
	if c == nil || c.rdb == nil {
		return
	}
	if err := c.rdb.Set(ctx, key, val, ttl).Err(); err != nil && c.logger != nil {
		c.logger.Debug("response cache set failed", "key", key, "error", err)
	}
}

// ResponseKey derives a deterministic cache key from the billable request
// fields. Streaming requests must never be cached by the caller.
//
// Prompt text is normalized (CRLF→LF, outer whitespace trimmed) so that
// requests differing only in transport-level whitespace collide on the same
// key and serve from cache — each such hit is 100% margin. Normalization stays
// conservative on purpose: internal whitespace is preserved because it is
// significant to the model (e.g. code), so we never risk serving a wrong
// cached answer for a materially different prompt.
func ResponseKey(req provider.ChatRequest) string {
	var b strings.Builder
	b.WriteString(req.Model)
	b.WriteByte(0)
	b.WriteString(normalizePrompt(req.System))
	b.WriteByte(0)
	for _, m := range req.Messages {
		b.WriteString(m.Role)
		b.WriteByte(1)
		b.WriteString(normalizePrompt(m.Content))
		b.WriteByte(0)
	}
	b.WriteString(strconv.Itoa(req.MaxTokens))
	b.WriteByte(0)
	if req.Temperature != nil {
		b.WriteString(strconv.FormatFloat(*req.Temperature, 'f', -1, 64))
	}
	// Tools change what the model may emit, so they must key the entry.
	b.WriteByte(0)
	for _, t := range req.Tools {
		b.WriteString(t.Type)
		b.WriteByte(1)
		b.WriteString(t.Name)
		b.WriteByte(1)
		b.Write(t.Parameters)
		b.WriteByte(0)
	}
	b.WriteString(req.ToolChoice)
	// Native-vision requests reach the cache with images still attached and no
	// system rewrite (the fallback pipeline only rewrites System for text-only
	// models). Without hashing the bytes, two different images sharing the same
	// prompt collide and one image's answer is served for the other.
	for _, img := range req.VisionImages {
		b.WriteByte(0)
		b.WriteString(img.MediaType)
		b.WriteByte(1)
		b.WriteString(crypto.SHA256Hex(string(img.Data)))
	}
	sum := crypto.SHA256Hex(b.String())
	return "resp:v3:" + sum
}

// normalizePrompt canonicalizes transport-level whitespace without altering the
// prompt's meaning: line endings become LF and leading/trailing whitespace is
// stripped. Internal whitespace is left intact.
func normalizePrompt(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}
