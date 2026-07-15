// Package cache provides the gateway's Redis-backed cache client.
//
// It follows the standard go-redis connection pattern: parse REDIS_URL with
// redis.ParseURL (which handles both redis:// and TLS rediss:// schemes, e.g.
// Upstash) and construct a client from the parsed options.
package cache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Client wraps a go-redis client for use across the gateway.
type Client struct {
	*redis.Client
}

// New parses the given Redis URL and returns a connected Client.
//
// The url may use either scheme:
//
//	redis://host:6379/0             // plaintext
//	rediss://default:token@host:6379 // TLS (Upstash, etc.)
//
// TLS is enabled automatically for rediss:// URLs.
func New(ctx context.Context, url string) (*Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("cache: parse REDIS_URL: %w", err)
	}

	rdb := redis.NewClient(opt)

	// Fail fast if the connection is not usable.
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("cache: ping redis: %w", err)
	}

	return &Client{Client: rdb}, nil
}
