package events

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestIntegrationProcessOnce(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()
	event := newTestEvent(t)

	failed := errors.New("effect failed")
	err := ProcessOnce(ctx, pool, event.ID, func(pgx.Tx) error { return failed })
	if !errors.Is(err, failed) {
		t.Fatalf("ProcessOnce() error = %v, want %v", err, failed)
	}
	if n := count(t, pool, "SELECT count(*) FROM processed_events"); n != 0 {
		t.Fatalf("rows after a failed effect = %d, want 0", n)
	}

	var runs atomic.Int32
	effect := func(pgx.Tx) error {
		runs.Add(1)
		return nil
	}

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ProcessOnce(ctx, pool, event.ID, effect); err != nil {
				t.Errorf("ProcessOnce: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := runs.Load(); got != 1 {
		t.Errorf("effect ran %d times, want 1", got)
	}
}

func TestIntegrationProcessOncePermanentError(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()

	// An event id that is not a UUID is permanent: the insert fails with
	// SQLSTATE 22P02 and no redelivery can fix it.
	ran := false
	err := ProcessOnce(ctx, pool, "not-a-uuid", func(pgx.Tx) error {
		ran = true
		return nil
	})
	if !errors.Is(err, ErrPermanent) {
		t.Fatalf("ProcessOnce() error = %v, want ErrPermanent", err)
	}
	if ran {
		t.Error("effect ran for an id that was never recorded")
	}
	if n := count(t, pool, "SELECT count(*) FROM processed_events"); n != 0 {
		t.Fatalf("rows after a rejected id = %d, want 0", n)
	}

	// A failing effect is not permanent: a redelivery should try again.
	event := newTestEvent(t)
	failed := errors.New("effect failed")
	err = ProcessOnce(ctx, pool, event.ID, func(pgx.Tx) error { return failed })
	if errors.Is(err, ErrPermanent) {
		t.Errorf("effect error = %v, must not be ErrPermanent", err)
	}
	if !errors.Is(err, failed) {
		t.Errorf("effect error = %v, want %v", err, failed)
	}
}
