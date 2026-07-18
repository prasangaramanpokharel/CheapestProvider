// Package ratelimit provides a per-key token-bucket limiter for HTTP handlers.
// Keys are opaque strings (e.g. an API-key id); each gets its own bucket, and
// idle buckets are evicted so memory stays bounded under key churn.
package ratelimit

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/prasanga/ai-gateway/pkg/response"
)

// Config tunes the limiter. RPS is the sustained per-key rate; Burst is the
// bucket size (max instantaneous requests). TTL evicts a key's bucket after it
// has been idle that long; zero disables eviction.
type Config struct {
	RPS   float64
	Burst int
	TTL   time.Duration
}

type bucket struct {
	lim  *rate.Limiter
	seen time.Time
}

// Limiter tracks one token bucket per key.
type Limiter struct {
	rps   rate.Limit
	burst int
	ttl   time.Duration

	mu      sync.Mutex
	buckets map[string]*bucket
	now     func() time.Time
}

// New builds a Limiter from cfg.
func New(cfg Config) *Limiter {
	return &Limiter{
		rps:     rate.Limit(cfg.RPS),
		burst:   cfg.Burst,
		ttl:     cfg.TTL,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}
}

// Allow reports whether a request for key may proceed now.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{lim: rate.NewLimiter(l.rps, l.burst)}
		l.buckets[key] = b
	}
	b.seen = now
	if l.ttl > 0 {
		l.evict(now)
	}
	return b.lim.Allow()
}

// evict drops buckets idle longer than ttl. Caller holds l.mu.
func (l *Limiter) evict(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.seen) > l.ttl {
			delete(l.buckets, k)
		}
	}
}

// Middleware throttles requests using key(r) as the bucket key. Requests whose
// key is empty are not limited. Over-limit requests get a 429 in the standard
// error envelope.
func (l *Limiter) Middleware(key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			k := key(r)
			if k != "" && !l.Allow(k) {
				response.Err(w, http.StatusTooManyRequests, "rate_limited", "too many requests")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
