package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/propagation"
)

// AddToOutbox writes the event into the service's outbox table. It takes only a
// transaction, so an event cannot be written apart from the business change it
// reports. The relay publishes it after the commit.
//
// The event must pass validateEnvelope (type, id and venue), so a hand-built
// envelope cannot slip through to the database. The stored payload is the whole
// envelope. When the event has no traceparent, the one of the span in ctx is
// used.
func AddToOutbox(ctx context.Context, tx pgx.Tx, event Envelope) error {
	if err := validateEnvelope(event); err != nil {
		return err
	}
	if event.Traceparent == "" {
		event.Traceparent = traceparent(ctx)
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("events: marshal %s: %w", event.Type, err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO outbox (event_id, venue_id, subject, payload) VALUES ($1, $2, $3, $4)`,
		event.ID, event.VenueID, event.Type, payload)
	if err != nil {
		return fmt.Errorf("events: add %s to outbox: %w", event.Type, err)
	}

	return nil
}

func traceparent(ctx context.Context) string {
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	return carrier.Get("traceparent")
}
