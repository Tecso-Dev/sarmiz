// Package db provides PostgreSQL pool helpers for Sarmiz services.
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DefaultMaxConns is the pool size every service starts with unless it
// overrides it with WithMaxConns.
const DefaultMaxConns int32 = 10

// DefaultPingTimeout bounds the initial connection check in Connect.
const DefaultPingTimeout = 5 * time.Second

type options struct {
	maxConns int32
	minConns int32
}

// Option customizes the pool configuration.
type Option func(*options)

// WithMaxConns overrides the default maximum pool size.
func WithMaxConns(n int32) Option {
	return func(o *options) { o.maxConns = n }
}

// WithMinConns sets the minimum number of idle connections kept open.
func WithMinConns(n int32) Option {
	return func(o *options) { o.minConns = n }
}

// Connect parses connString, applies the Sarmiz defaults and options,
// creates the pool and verifies it with a bounded ping. On failure the
// pool is closed and the error wrapped with %w.
func Connect(ctx context.Context, connString string, opts ...Option) (*pgxpool.Pool, error) {
	cfg, err := newPoolConfig(connString, opts...)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, DefaultPingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}

	return pool, nil
}

// InTx runs fn in a transaction. It rolls back when fn returns an error
// and commits otherwise.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("db: begin: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: commit: %w", err)
	}

	return nil
}

func newPoolConfig(connString string, opts ...Option) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("db: parse config: %w", err)
	}

	o := options{maxConns: DefaultMaxConns}
	for _, opt := range opts {
		opt(&o)
	}

	cfg.MaxConns = o.maxConns
	if o.minConns > 0 {
		cfg.MinConns = o.minConns
	}

	return cfg, nil
}
