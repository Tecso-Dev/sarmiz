package events

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type fakePublisher struct {
	mu   sync.Mutex
	err  error
	sent []string
	// attempts counts every Publish call, so a test can tell how many rows the
	// batch actually tried.
	attempts int
	// failIDs makes Publish fail for exactly those message ids, so a test can
	// fail chosen rows and let the rest through. Set before the relay runs.
	failIDs map[string]bool

	// When block is not nil, Publish reports on started and waits for block.
	started chan struct{}
	block   chan struct{}
}

func (p *fakePublisher) Publish(ctx context.Context, _, msgID string, _ []byte) error {
	p.mu.Lock()
	p.attempts++
	p.mu.Unlock()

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

	if p.failIDs[msgID] {
		return errors.New("publish failed for this id")
	}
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

// addEventAt inserts an event with an explicit created_at, so a test controls
// the order the relay reads rows in.
func addEventAt(t *testing.T, pool *pgxpool.Pool, event Envelope, createdAt time.Time) {
	t.Helper()

	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO outbox (event_id, venue_id, subject, payload, created_at) VALUES ($1, $2, $3, $4, $5)`,
		event.ID, event.VenueID, event.Type, payload, createdAt); err != nil {
		t.Fatalf("insert outbox row: %v", err)
	}
}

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

func TestIntegrationRelayContinuesPastFailedRow(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()

	base := time.Now()
	first := newTestEvent(t)
	second := newTestEvent(t)
	third := newTestEvent(t)
	// The two failed rows sort before the good one, so a relay that stopped at
	// the first failure would never reach the good row.
	addEventAt(t, pool, first, base)
	addEventAt(t, pool, second, base.Add(time.Millisecond))
	addEventAt(t, pool, third, base.Add(2*time.Millisecond))

	publisher := &fakePublisher{failIDs: map[string]bool{first.ID: true, second.ID: true}}
	relay := NewRelay(pool, publisher, nil)

	sent, err := relay.PublishBatch(ctx)
	if err == nil {
		t.Error("PublishBatch() error = nil, want the publish failure")
	}
	if sent != 1 {
		t.Errorf("PublishBatch() sent = %d, want 1", sent)
	}
	if len(publisher.sent) != 1 || publisher.sent[0] != third.ID {
		t.Errorf("published = %v, want [%s]", publisher.sent, third.ID)
	}
	if n := count(t, pool, sentQuery); n != 1 {
		t.Errorf("sent rows = %d, want 1", n)
	}
	if n := count(t, pool, unsentQuery); n != 2 {
		t.Errorf("unsent rows = %d, want 2 (the failed rows stay for retry)", n)
	}
}

func TestIntegrationRelayStopsBatchOnPublishTimeout(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()

	base := time.Now()
	for i := range 4 {
		addEventAt(t, pool, newTestEvent(t), base.Add(time.Duration(i)*time.Millisecond))
	}

	// A frozen broker: Publish never answers and waits for its context to end,
	// so every attempt ends at the publish timeout.
	publisher := &fakePublisher{started: make(chan struct{}, relayBatchSize), block: make(chan struct{})}
	relay := NewRelay(pool, publisher, nil)

	start := time.Now()
	sent, err := relay.PublishBatch(ctx)
	elapsed := time.Since(start)

	if err == nil {
		t.Error("PublishBatch() error = nil, want the publish timeout")
	}
	if sent != 0 {
		t.Errorf("PublishBatch() sent = %d, want 0", sent)
	}
	// The batch stops at the first timeout instead of making every row wait
	// its own timeout: four frozen rows cost one timeout, not four.
	if publisher.attempts != 1 {
		t.Errorf("publish attempts = %d, want 1", publisher.attempts)
	}
	if elapsed > 3*publishTimeout {
		t.Errorf("PublishBatch took %v, want about one publish timeout (%v)", elapsed, publishTimeout)
	}
	if n := count(t, pool, unsentQuery); n != 4 {
		t.Errorf("unsent rows = %d, want 4", n)
	}
}

func TestIntegrationRelayLogsOutageOnce(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()
	addEvent(t, pool)

	capLog := &captureLogger{}
	publisher := &fakePublisher{err: errors.New("broker is down")}
	relay := NewRelay(pool, publisher, slog.New(capLog))

	// The broker stays down across three ticks: the failure is logged once,
	// not every tick.
	relay.drain(ctx)
	relay.drain(ctx)
	relay.drain(ctx)
	if n := capLog.count(slog.LevelWarn, "outbox publish failed"); n != 1 {
		t.Errorf("warn lines while down = %d, want 1", n)
	}

	// The broker recovers: the resume is logged once.
	publisher.err = nil
	relay.drain(ctx)
	relay.drain(ctx)
	if n := capLog.count(slog.LevelInfo, "outbox publishing resumed"); n != 1 {
		t.Errorf("resumed lines = %d, want 1", n)
	}
}

func TestIntegrationRelayRepeatsWarningDuringOutage(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	ctx := context.Background()

	// A row that always fails, then the broker goes down behind it: the
	// warning must not go silent after the first line.
	bad := addEvent(t, pool)
	publisher := &fakePublisher{failIDs: map[string]bool{bad.ID: true}}
	capLog := &captureLogger{}
	relay := NewRelay(pool, publisher, slog.New(capLog))
	relay.warnInterval = 50 * time.Millisecond

	// The reported error names the event, so the bad row can be found.
	if _, err := relay.PublishBatch(ctx); err == nil || !strings.Contains(err.Error(), bad.ID) {
		t.Errorf("PublishBatch() error = %v, want it to name event %s", err, bad.ID)
	}

	relay.drain(ctx)
	if n := capLog.count(slog.LevelWarn, "outbox publish failed"); n != 1 {
		t.Errorf("warn lines after the bad row = %d, want 1", n)
	}

	// The broker is down now. Before the fix degraded stayed true forever and
	// this outage produced no warning at all.
	publisher.err = errors.New("broker is down")
	time.Sleep(60 * time.Millisecond) // past warnInterval
	relay.drain(ctx)
	if n := capLog.count(slog.LevelWarn, "outbox publish failed"); n != 2 {
		t.Errorf("warn lines after the outage = %d, want 2 (the warning repeats)", n)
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

func TestRegisterOutboxLag(t *testing.T) {
	t.Parallel()

	// Registering twice must not panic; the sync.Once makes it idempotent.
	registerOutboxLag()
	registerOutboxLag()

	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, f := range families {
		if f.GetName() == "outbox_lag_seconds" {
			return
		}
	}
	t.Error("outbox_lag_seconds not registered after registerOutboxLag")
}
