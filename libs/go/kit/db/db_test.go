package db

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNewPoolConfigDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := newPoolConfig("postgres://localhost/db?sslmode=disable")
	if err != nil {
		t.Fatalf("newPoolConfig: %v", err)
	}

	if cfg.MaxConns != DefaultMaxConns {
		t.Fatalf("MaxConns = %d, want %d", cfg.MaxConns, DefaultMaxConns)
	}
}

func TestNewPoolConfigOptions(t *testing.T) {
	t.Parallel()

	cfg, err := newPoolConfig("postgres://localhost/db?sslmode=disable",
		WithMaxConns(3),
		WithMinConns(1),
	)
	if err != nil {
		t.Fatalf("newPoolConfig: %v", err)
	}

	if cfg.MaxConns != 3 {
		t.Fatalf("MaxConns = %d, want 3", cfg.MaxConns)
	}
	if cfg.MinConns != 1 {
		t.Fatalf("MinConns = %d, want 1", cfg.MinConns)
	}
}

func TestNewPoolConfigInvalidConnString(t *testing.T) {
	t.Parallel()

	if _, err := newPoolConfig("not a conn string"); err == nil {
		t.Fatal("newPoolConfig() = nil error, want error")
	}
}

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	connString := os.Getenv("TEST_DATABASE_URL")
	if connString == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	pool, err := Connect(context.Background(), connString)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

func TestIntegrationConnectUsesDefaultMaxConns(t *testing.T) {
	t.Parallel()

	pool := integrationPool(t)

	if pool.Stat().MaxConns() != DefaultMaxConns {
		t.Fatalf("MaxConns = %d, want %d", pool.Stat().MaxConns(), DefaultMaxConns)
	}
}

func TestIntegrationInTxCommits(t *testing.T) {
	t.Parallel()

	pool := integrationPool(t)

	if err := InTx(context.Background(), pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), "select 1")
		return err
	}); err != nil {
		t.Fatalf("InTx: %v", err)
	}
}

func TestIntegrationInTxRollsBackOnError(t *testing.T) {
	t.Parallel()

	pool := integrationPool(t)

	wantErr := errors.New("fail inside tx")
	err := InTx(context.Background(), pool, func(tx pgx.Tx) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("InTx error = %v, want %v", err, wantErr)
	}
}
