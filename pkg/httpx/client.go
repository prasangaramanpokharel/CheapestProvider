// Package httpx holds small HTTP helpers shared across handlers and clients.
// Response writing delegates to pkg/response so the wire format lives in one
// place.
package httpx

import (
	"net/http"
	"time"
)

// Client returns an *http.Client with the given timeout and the default
// transport. Use it instead of constructing http.Client literals so timeout
// behavior is consistent across outbound callers.
func Client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// PooledClient returns an *http.Client tuned for repeated calls to a single
// upstream host: it keeps a large warm keep-alive pool so concurrent requests
// past the default per-host cap of 2 avoid a fresh TLS handshake each time.
func PooledClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: PooledTransport()}
}

// PooledTransport clones the default transport and raises its idle-connection
// limits for high-concurrency traffic to one host.
func PooledTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 100
	t.MaxIdleConnsPerHost = 100
	t.IdleConnTimeout = 90 * time.Second
	return t
}
