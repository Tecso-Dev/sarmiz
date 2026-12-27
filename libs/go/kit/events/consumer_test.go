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
