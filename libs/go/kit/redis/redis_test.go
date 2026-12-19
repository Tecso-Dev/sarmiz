package redis

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestParseAddrHostPort(t *testing.T) {
	t.Parallel()

	opts, err := parseAddr("localhost:6379")
	if err != nil {
		t.Fatalf("parseAddr: %v", err)
	}
	if opts.Addr != "localhost:6379" {
		t.Fatalf("Addr = %q, want %q", opts.Addr, "localhost:6379")
	}
}

func TestParseAddrURL(t *testing.T) {
	t.Parallel()

	opts, err := parseAddr("redis://user:pass@localhost:6380/3")
	if err != nil {
		t.Fatalf("parseAddr: %v", err)
	}
	if opts.Addr != "localhost:6380" {
		t.Fatalf("Addr = %q, want %q", opts.Addr, "localhost:6380")
	}
	if opts.Password != "pass" {
		t.Fatalf("Password = %q, want %q", opts.Password, "pass")
	}
	if opts.DB != 3 {
		t.Fatalf("DB = %d, want 3", opts.DB)
	}
}

func TestParseAddrInvalidURL(t *testing.T) {
	t.Parallel()

	if _, err := parseAddr("redis://::://bad"); err == nil {
		t.Fatal("parseAddr() = nil error, want error")
	}
}

func TestIntegrationNewAndRoundTrip(t *testing.T) {
	t.Parallel()

	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set")
	}

	ctx := context.Background()
	client, err := New(ctx, addr)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	key := "kit-test:" + t.Name()
	err = client.Set(ctx, key, "value", time.Minute).Err()
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Del(context.Background(), key).Err()
	})

	got, err := client.Get(ctx, key).Result()
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "value" {
		t.Fatalf("value = %q, want %q", got, "value")
	}
}
