// Package redis provides a Redis client helper for Sarmiz services.
package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// DefaultPingTimeout bounds the initial connection check in New.
const DefaultPingTimeout = 5 * time.Second

// New connects to Redis at addr, which is either a host:port pair or a
// redis:// or rediss:// URL, and verifies the connection with a bounded
// ping. On failure the client is closed and the error wrapped with %w.
func New(ctx context.Context, addr string) (*redis.Client, error) {
	opts, err := parseAddr(addr)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opts)

	pingCtx, cancel := context.WithTimeout(ctx, DefaultPingTimeout)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis: ping: %w", err)
	}

	return client, nil
}

func parseAddr(addr string) (*redis.Options, error) {
	if !strings.Contains(addr, "://") {
		return &redis.Options{Addr: addr}, nil
	}

	opts, err := redis.ParseURL(addr)
	if err != nil {
		return nil, fmt.Errorf("redis: parse url: %w", err)
	}

	return opts, nil
}
