package events

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
)

// ProcessOnce runs effect for an event that this service has not processed yet.
// The processed_events row and the effect share one transaction: when effect
// fails, both are rolled back and a redelivery tries again. A repeated event
// returns nil without running effect, so the caller can acknowledge it.
func ProcessOnce(ctx context.Context, pool *pgxpool.Pool, eventID string, effect func(tx pgx.Tx) error) error {
	return db.InTx(ctx, pool, func(tx pgx.Tx) error {
		// A concurrent delivery of the same event waits here until the first
		// one commits or rolls back.
		tag, err := tx.Exec(ctx,
			`INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT (event_id) DO NOTHING`,
			eventID)
		if err != nil {
			return fmt.Errorf("events: record processed event: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}

		return effect(tx)
	})
}
