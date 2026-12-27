package events

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

type fakePublisher struct {
	mu   sync.Mutex
	err  error
	sent []string

	// When block is not nil, Publish reports on started and waits for block.
	started chan struct{}
	block   chan struct{}
}

func (p *fakePublisher) Publish(ctx context.Context, _, msgID string, _ []byte) error {
	if p.block != nil {
		p.started <- struct{}{}
		select {
		case <-p.block:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.err != nil {
		return p.err
	}
	p.sent = append(p.sent, msgID)
	return nil
}

const (
	unsentQuery = "SELECT count(*) FROM outbox WHERE sent_at IS NULL"
	sentQuery   = "SELECT count(*) FROM outbox WHERE sent_at IS NOT NULL"
)

// Not parallel: it reads the process-wide lag gauge.
func TestIntegrationRelayKeepsRowsWhileBrokerIsDown(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	first := addEvent(t, pool)
	second := addEvent(t, pool)

	publisher := &fakePublisher{err: errors.New("broker is down")}
	relay := NewRelay(pool, publisher, nil)

	if sent, err := relay.PublishBatch(ctx); err == nil || sent != 0 {
		t.Fatalf("PublishBatch() = (%d, %v), want (0, error)", sent, err)
	}
	if n := count(t, pool, unsentQuery); n != 2 {
		t.Fatalf("unsent rows = %d, want 2", n)
	}
	if err := relay.updateLag(ctx); err != nil {
		t.Fatalf("updateLag: %v", err)
	}
	if lag := testutil.ToFloat64(outboxLagSeconds); lag <= 0 {
		t.Errorf("lag with unsent rows = %v, want more than 0", lag)
	}

	publisher.err = nil

	if sent, err := relay.PublishBatch(ctx); err != nil || sent != 2 {
		t.Fatalf("PublishBatch() = (%d, %v), want (2, nil)", sent, err)
	}
	if len(publisher.sent) != 2 || publisher.sent[0] != first.ID || publisher.sent[1] != second.ID {
		t.Errorf("published = %v, want [%s %s]", publisher.sent, first.ID, second.ID)
	}
	if n := count(t, pool, sentQuery); n != 2 {
		t.Errorf("sent rows = %d, want 2", n)
	}
	if err := relay.updateLag(ctx); err != nil {
		t.Fatalf("updateLag: %v", err)
	}
	if lag := testutil.ToFloat64(outboxLagSeconds); lag != 0 {
		t.Errorf("lag with nothing waiting = %v, want 0", lag)
	}
}

func TestIntegrationTwoRelaysDoNotPublishTheSameRow(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()
	event := addEvent(t, pool)

	slow := &fakePublisher{started: make(chan struct{}, 1), block: make(chan struct{})}
	other := &fakePublisher{}

	done := make(chan error, 1)
	go func() {
		_, err := NewRelay(pool, slow, nil).PublishBatch(ctx)
		done <- err
	}()

	select {
	case <-slow.started:
	case <-time.After(5 * time.Second):
		t.Fatal("first relay did not start publishing")
	}

	// The first relay holds the row lock, so the second one finds nothing.
	sent, err := NewRelay(pool, other, nil).PublishBatch(ctx)
	close(slow.block)
	if err != nil || sent != 0 {
		t.Errorf("second relay = (%d, %v), want (0, nil)", sent, err)
	}

	if err := <-done; err != nil {
		t.Fatalf("first relay: %v", err)
	}
	if len(slow.sent) != 1 || slow.sent[0] != event.ID || len(other.sent) != 0 {
		t.Errorf("published = %v and %v, want the event once", slow.sent, other.sent)
	}
}

func TestIntegrationRelayRunStopsWithContext(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	addEvent(t, pool)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		NewRelay(pool, &fakePublisher{}, nil).Run(ctx)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for count(t, pool, unsentQuery) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("Run did not publish the event")
		}
		time.Sleep(20 * time.Millisecond)
	}

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}
