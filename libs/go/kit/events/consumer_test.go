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

	// Ids that are not a UUID are permanent: ProcessOnce rejects them before
	// the transaction and no redelivery can fix them. The null byte used to
	// reach the database as a plain error (SQLSTATE 22021) and be redelivered
	// forever; the id check catches it here.
	for _, id := range []string{"not-a-uuid", "", "123e4567-e12b-12d3-a456-426614174000\x00"} {
		ran := false
		err := ProcessOnce(ctx, pool, id, func(pgx.Tx) error {
			ran = true
			return nil
		})
		if !errors.Is(err, ErrPermanent) {
			t.Errorf("ProcessOnce(%q) error = %v, want ErrPermanent", id, err)
		}
		if ran {
			t.Errorf("effect ran for %q, which was never recorded", id)
		}
	}
	if n := count(t, pool, "SELECT count(*) FROM processed_events"); n != 0 {
		t.Fatalf("rows after rejected ids = %d, want 0", n)
	}

	// A failing effect is not permanent: a redelivery should try again.
	event := newTestEvent(t)
	failed := errors.New("effect failed")
	err := ProcessOnce(ctx, pool, event.ID, func(pgx.Tx) error { return failed })
	if errors.Is(err, ErrPermanent) {
		t.Errorf("effect error = %v, must not be ErrPermanent", err)
	}
	if !errors.Is(err, failed) {
		t.Errorf("effect error = %v, want %v", err, failed)
	}
}
