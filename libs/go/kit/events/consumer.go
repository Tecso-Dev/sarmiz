package events

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
)

// ErrPermanent marks an error that retrying cannot fix, so a consumer should
// acknowledge the event or dead-letter it instead of redelivering it forever.
// Test for it with errors.Is.
var ErrPermanent = errors.New("events: permanent error")

// pgInvalidTextRepresentation is the SQLSTATE Postgres returns for a value that
// does not fit the column type, such as an event id that is not a UUID.
const pgInvalidTextRepresentation = "22P02"

// isPermanentErr reports whether err is a database error retrying cannot fix.
func isPermanentErr(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == pgInvalidTextRepresentation
	}
	return false
}

// ProcessOnce runs effect for an event that this service has not processed yet.
// The processed_events row and the effect share one transaction: when effect
// fails, both are rolled back and a redelivery tries again. A repeated event
// returns nil without running effect, so the caller can acknowledge it.
//
// An event id that is not a UUID is a permanent error: the insert fails with
// SQLSTATE 22P02 and no redelivery can fix it, so ProcessOnce wraps it with
// ErrPermanent for the caller to detect.
func ProcessOnce(ctx context.Context, pool *pgxpool.Pool, eventID string, effect func(tx pgx.Tx) error) error {
	return db.InTx(ctx, pool, func(tx pgx.Tx) error {
		// A concurrent delivery of the same event waits here until the first
		// one commits or rolls back.
		tag, err := tx.Exec(ctx,
			`INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT (event_id) DO NOTHING`,
			eventID)
		if err != nil {
			if isPermanentErr(err) {
				return fmt.Errorf("events: record processed event: %w: %w", ErrPermanent, err)
			}
			return fmt.Errorf("events: record processed event: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}

		return effect(tx)
	})
}
