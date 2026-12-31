package events

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
)

const (
	relayInterval  = time.Second
	relayBatchSize = 50
	publishTimeout = 5 * time.Second
	// defaultWarnInterval is how long the degraded warning waits before
	// repeating while the problem lasts: at most 288 lines a day instead of
	// one line per tick. NewRelay copies it into the relay, so a test can
	// shorten it.
	defaultWarnInterval = 5 * time.Minute
)

var outboxLagSeconds = prometheus.NewGauge(prometheus.GaugeOpts{
	Name: "outbox_lag_seconds",
	Help: "Age of the oldest event that is not published yet.",
})

// registerOutboxLagOnce registers the gauge the first time a relay is built.
// Registering at import would expose outbox_lag_seconds for every service that
// imports the package, including ones that only consume events, which would
// report a fake zero. Tying registration to NewRelay means the metric exists
// only where a relay exists, so an alert can fire when it is absent.
var registerOutboxLagOnce sync.Once

func registerOutboxLag() {
	registerOutboxLagOnce.Do(func() {
		prometheus.MustRegister(outboxLagSeconds)
	})
}

// Publisher sends one message to the broker.
type Publisher interface {
	// Publish returns nil only after the broker has stored the message. msgID
	// is the event id, so the broker can drop a copy that is sent again.
	Publish(ctx context.Context, subject, msgID string, payload []byte) error
}

// Relay publishes the rows of a service's outbox table. Delivery is at least
// once: consumers must use ProcessOnce. With several replicas, events are not
// guaranteed to arrive in the order they were written.
type Relay struct {
	pool      *pgxpool.Pool
	publisher Publisher
	logger    *slog.Logger

	// degraded is true once a publish has failed and stays true until a publish
	// succeeds again. While it is true the warning repeats at most every
	// warnInterval, so an outage that lasts keeps being reported instead of
	// going silent after the first line. Only read and written by the
	// goroutine running Run.
	degraded     bool
	warnInterval time.Duration
	lastWarned   time.Time
}

// NewRelay returns a relay. A nil logger falls back to slog.Default(). The first
// relay built also registers the outbox_lag_seconds gauge, so the metric exists
// only for services that actually run a relay.
func NewRelay(pool *pgxpool.Pool, publisher Publisher, logger *slog.Logger) *Relay {
	if logger == nil {
		logger = slog.Default()
	}
	registerOutboxLag()
	return &Relay{pool: pool, publisher: publisher, logger: logger, warnInterval: defaultWarnInterval}
}

// Run publishes waiting events until ctx is done. A failure is logged and
// retried on the next tick.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(relayInterval)
	defer ticker.Stop()

	for {
		r.drain(ctx)

		if err := r.updateLag(ctx); err != nil && ctx.Err() == nil {
			r.logger.WarnContext(ctx, "outbox lag not measured", slog.String("error", err.Error()))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// drain publishes batches for as long as full ones are waiting.
func (r *Relay) drain(ctx context.Context) {
	for ctx.Err() == nil {
		sent, err := r.PublishBatch(ctx)
		if err != nil {
			if ctx.Err() == nil {
				r.noteFailure(ctx, err)
			}
			return
		}
		r.noteResumed(ctx)
		if sent < relayBatchSize {
			return
		}
	}
}

// noteFailure logs a publish failure, and repeats it while the problem lasts:
// at most one line every warnInterval instead of one per tick. Without the
// repeat, one row that always fails keeps degraded true forever and a real
// outage behind it is never logged.
func (r *Relay) noteFailure(ctx context.Context, err error) {
	if r.degraded && time.Since(r.lastWarned) < r.warnInterval {
		return
	}
	r.degraded = true
	r.lastWarned = time.Now()
	r.logger.WarnContext(ctx, "outbox publish failed", slog.String("error", err.Error()))
}

// noteResumed logs once when publishing works again after a failure.
func (r *Relay) noteResumed(ctx context.Context) {
	if !r.degraded {
		return
	}
	r.degraded = false
	r.logger.InfoContext(ctx, "outbox publishing resumed")
}

type outboxRow struct {
	EventID string
	Subject string
	Payload []byte
}

// PublishBatch publishes up to one batch of waiting events, oldest first, and
// returns how many it sent. The rows stay locked while they are published, and
// other relays skip locked rows, so two replicas never take the same event.
// It keeps going past a row that cannot be published, so one bad event does not
// hold back the rows behind it; the failed row stays unsent and is retried on
// the next tick. Only the first failure is reported. A timeout stops the batch
// instead: the broker is not answering, so every other row would wait just as
// long.
//
// It reads the events of every venue on purpose: the outbox is the service's
// own queue, and no venue's caller can reach this query.
func (r *Relay) PublishBatch(ctx context.Context) (int, error) {
	sent := 0
	var publishErr error

	err := db.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT event_id::text, subject, payload FROM outbox
			WHERE sent_at IS NULL
			ORDER BY created_at, event_id
			LIMIT $1
			FOR UPDATE SKIP LOCKED`, relayBatchSize)
		if err != nil {
			return fmt.Errorf("read outbox: %w", err)
		}

		batch, err := pgx.CollectRows(rows, pgx.RowToStructByPos[outboxRow])
		if err != nil {
			return fmt.Errorf("read outbox: %w", err)
		}

		for _, row := range batch {
			publishCtx, cancel := context.WithTimeout(ctx, publishTimeout)
			err := r.publisher.Publish(publishCtx, row.Subject, row.EventID, row.Payload)
			cancel()
			if err != nil {
				// Keep going past this row: it stays unsent and is
				// retried on the next tick, but the rows behind it must
				// be sent now. Only the first failure is reported, and it
				// names the event so the bad row can be found.
				if publishErr == nil {
					publishErr = fmt.Errorf("publish %s, event %s: %w", row.Subject, row.EventID, err)
				}
				// A timeout means the broker does not answer, not that this
				// row is bad: every other row would wait just as long, so
				// stop the batch. The rows stay unsent and are retried on
				// the next tick.
				if errors.Is(err, context.DeadlineExceeded) {
					break
				}
				continue
			}

			if _, err := tx.Exec(ctx,
				`UPDATE outbox SET sent_at = NOW() WHERE event_id = $1`, row.EventID); err != nil {
				return fmt.Errorf("mark sent: %w", err)
			}
			sent++
		}

		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("events: %w", err)
	}
	if publishErr != nil {
		return sent, fmt.Errorf("events: %w", publishErr)
	}

	return sent, nil
}

func (r *Relay) updateLag(ctx context.Context) error {
	var seconds float64
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(EXTRACT(EPOCH FROM NOW() - MIN(created_at)), 0)::float8
		FROM outbox WHERE sent_at IS NULL`).Scan(&seconds)
	if err != nil {
		return fmt.Errorf("events: outbox lag: %w", err)
	}

	outboxLagSeconds.Set(seconds)
	return nil
}
