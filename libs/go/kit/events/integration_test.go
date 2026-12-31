package events

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
)

// testSchema has the columns of the outbox and processed_events tables in the
// order service's first migration. The kit must not depend on a service, so
// they are repeated here.
const testSchema = `
CREATE TABLE outbox (
    event_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id UUID NOT NULL,
    subject TEXT NOT NULL,
    payload JSONB NOT NULL,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

// testPool returns a pool whose tables live in a schema of their own, so tests
// do not see each other's rows.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	connString := os.Getenv("TEST_DATABASE_URL")
	if connString == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := context.Background()

	id, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID: %v", err)
	}
	schema := "events_test_" + strings.ReplaceAll(id, "-", "")

	admin, err := pgxpool.New(ctx, connString)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(admin.Close)

	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop schema: %v", err)
		}
	})

	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	// Cleanups run last in, first out: this pool closes before the drop.
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, testSchema); err != nil {
		t.Fatalf("create tables: %v", err)
	}

	return pool
}

func newTestEvent(t *testing.T) Envelope {
	t.Helper()

	event, err := New("sarmiz.order.order.created", testVenueID, map[string]string{"order_id": "o-1"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return event
}

func addEvent(t *testing.T, pool *pgxpool.Pool) Envelope {
	t.Helper()

	event := newTestEvent(t)
	if err := db.InTx(context.Background(), pool, func(tx pgx.Tx) error {
		return AddToOutbox(context.Background(), tx, event)
	}); err != nil {
		t.Fatalf("AddToOutbox: %v", err)
	}
	return event
}

func count(t *testing.T, pool *pgxpool.Pool, query string) int {
	t.Helper()

	var n int
	if err := pool.QueryRow(context.Background(), query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestIntegrationAddToOutboxFollowsTransaction(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()
	event := newTestEvent(t)

	rollback := errors.New("business change failed")
	err := db.InTx(ctx, pool, func(tx pgx.Tx) error {
		if err := AddToOutbox(ctx, tx, event); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("InTx error = %v, want %v", err, rollback)
	}
	if n := count(t, pool, "SELECT count(*) FROM outbox"); n != 0 {
		t.Fatalf("rows after rollback = %d, want 0", n)
	}

	stored := addEvent(t, pool)

	var id, venueID, subject string
	err = pool.QueryRow(ctx,
		"SELECT payload->>'id', venue_id::text, subject FROM outbox").Scan(&id, &venueID, &subject)
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if id != stored.ID || venueID != testVenueID || subject != stored.Type {
		t.Errorf("row = (%s, %s, %s), want the stored event", id, venueID, subject)
	}
}

func TestIntegrationAddToOutboxRejectsInvalidEnvelope(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()

	// "bad type" is the case that proves validation runs: subject has no
	// database constraint, so without validateEnvelope it would insert.
	tests := []struct {
		name  string
		event Envelope
	}{
		{"empty id", Envelope{Type: "sarmiz.order.order.created", VenueID: testVenueID}},
		{"id is not a uuid", Envelope{ID: "not-a-uuid", Type: "sarmiz.order.order.created", VenueID: testVenueID}},
		{"bad type", Envelope{ID: testVenueID, Type: "order.created", VenueID: testVenueID}},
		{"bad venue", Envelope{ID: testVenueID, Type: "sarmiz.order.order.created", VenueID: "venue-1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.InTx(ctx, pool, func(tx pgx.Tx) error {
				return AddToOutbox(ctx, tx, tt.event)
			})
			if err == nil {
				t.Fatalf("AddToOutbox accepted %q", tt.name)
			}
		})
	}

	if n := count(t, pool, "SELECT count(*) FROM outbox"); n != 0 {
		t.Fatalf("rows after rejected adds = %d, want 0", n)
	}
}
