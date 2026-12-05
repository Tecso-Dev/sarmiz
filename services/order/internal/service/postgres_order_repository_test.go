package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/domain"
)

func TestPostgresOrderRepository_Create(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	repo := NewPostgresOrderRepository(db)

	// Use a dedicated test venue so the test does not touch real venue data.
	order := domain.Order{
		VenueID:       "11111111-1111-4111-8111-111111111111",
		BusinessDate:  time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC),
		Type:          domain.OrderTypeDineIn,
		Status:        domain.OrderStatusPending,
		PaymentMethod: domain.PaymentMethodCounter,
		PaymentStatus: domain.PaymentStatusUnpaid,
		SubtotalRial:  150000,
		TotalRial:     150000,
		Locale:        "fa",
	}

	items := []domain.OrderItem{
		{
			VenueID:         order.VenueID,
			ItemID:          "22222222-2222-4222-8222-222222222222",
			NameSnapshot:    map[string]string{"fa": "چای"},
			UnitPriceRial:   50000,
			Quantity:        3,
			OptionsSnapshot: map[string]any{},
			LineTotalRial:   150000,
		},
	}

	order.IdempotencyKey = fmt.Sprintf("integration-%d", time.Now().UnixNano())
	order.IdempotencyRequestHash = "request-hash-v1"
	order.OrderTokenHash = "integration-token-hash"
	expiresAt := time.Date(2026, 11, 22, 0, 15, 0, 0, time.UTC)
	order.ExpiresAt = &expiresAt

	result, err := repo.Create(ctx, order, items)
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	created := result.Order

	if !result.Created {
		t.Fatal("expected a newly created order")
	}
	if created.ID == "" {
		t.Fatal("expected PostgreSQL to return the order ID")
	}
	if created.Code <= 0 {
		t.Fatalf("expected a positive daily order code, got %d", created.Code)
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("expected PostgreSQL to return created_at")
	}

	var storedTokenHash string
	var storedExpiresAt time.Time
	if err := db.QueryRowContext(ctx, `
		SELECT order_token_hash, expires_at
		FROM orders
		WHERE id = $1
	`, created.ID).Scan(&storedTokenHash, &storedExpiresAt); err != nil {
		t.Fatalf("read stored token hash and expiration: %v", err)
	}
	if storedTokenHash != order.OrderTokenHash {
		t.Fatal("expected PostgreSQL to store the order token hash")
	}
	if !storedExpiresAt.Equal(expiresAt) {
		t.Fatalf("expected stored expiration %v, got %v", expiresAt, storedExpiresAt)
	}

	var itemCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM order_items
		WHERE order_id = $1
	`, created.ID).Scan(&itemCount)
	if err != nil {
		t.Fatalf("count order items: %v", err)
	}
	if itemCount != len(items) {
		t.Fatalf("expected %d order items, got %d", len(items), itemCount)
	}

	var outboxCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM outbox
		WHERE venue_id = $1
		  AND subject = $2
		  AND payload->>'order_id' = $3
	`, order.VenueID, "order.created.v1", created.ID).Scan(&outboxCount)
	if err != nil {
		t.Fatalf("count outbox events: %v", err)
	}
	if outboxCount != 1 {
		t.Fatalf("expected one outbox event for order %s, got %d", created.ID, outboxCount)
	}

	// The preflight lookup must return the existing order without creating it again.
	foundResult, found, err := repo.FindIdempotent(ctx, order)
	if err != nil {
		t.Fatalf("find existing idempotent order: %v", err)
	}
	if !found {
		t.Fatal("expected FindIdempotent to find the existing order")
	}
	if foundResult.Created {
		t.Fatal("FindIdempotent must not report an order as newly created")
	}
	if foundResult.Order.ID != created.ID {
		t.Fatalf("expected existing order ID %s, got %s",
			created.ID, foundResult.Order.ID)
	}
	if foundResult.Order.ExpiresAt == nil || !foundResult.Order.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("expected lookup expiration %v, got %v",
			expiresAt, foundResult.Order.ExpiresAt)
	}

	conflictingLookup := order
	conflictingLookup.IdempotencyRequestHash = "different-request-hash"
	_, found, err = repo.FindIdempotent(ctx, conflictingLookup)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("expected FindIdempotent conflict, got %v", err)
	}
	if found {
		t.Fatal("conflicting request must not be reported as a successful replay")
	}

	// Replaying the same request must return the original order.
	replay, err := repo.Create(ctx, order, items)
	if err != nil {
		t.Fatalf("replay order: %v", err)
	}
	if replay.Created {
		t.Fatal("replay must not create a new order")
	}
	if replay.Order.ID != created.ID {
		t.Fatalf("expected original order ID %s, got %s",
			created.ID, replay.Order.ID)
	}
	if replay.Order.Code != created.Code {
		t.Fatalf("expected original order code %d, got %d",
			created.Code, replay.Order.Code)
	}
	if replay.Order.ExpiresAt == nil || !replay.Order.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("expected replay expiration %v, got %v", expiresAt, replay.Order.ExpiresAt)
	}

	// Reusing the key with a different request hash must conflict.
	conflictingOrder := order
	conflictingOrder.IdempotencyRequestHash = "different-request-hash"

	_, err = repo.Create(ctx, conflictingOrder, items)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("expected ErrIdempotencyConflict, got %v", err)
	}

	// Neither replay nor conflict may create another order, item or event.
	var orderCount, itemCountAfterReplay, outboxCountAfterReplay int

	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders
		WHERE venue_id = $1 AND idempotency_key = $2
	`, order.VenueID, order.IdempotencyKey).Scan(&orderCount); err != nil {
		t.Fatalf("count orders after replay: %v", err)
	}
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM order_items WHERE order_id = $1
	`, created.ID).Scan(&itemCountAfterReplay); err != nil {
		t.Fatalf("count items after replay: %v", err)
	}
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM outbox
		WHERE venue_id = $1
		  AND subject = $2
		  AND payload->>'order_id' = $3
	`, order.VenueID, "order.created.v1", created.ID).Scan(&outboxCountAfterReplay); err != nil {
		t.Fatalf("count outbox events after replay: %v", err)
	}

	if orderCount != 1 {
		t.Fatalf("expected one order for idempotency key, got %d", orderCount)
	}
	if itemCountAfterReplay != len(items) {
		t.Fatalf("expected %d items after replay, got %d",
			len(items), itemCountAfterReplay)
	}
	if outboxCountAfterReplay != 1 {
		t.Fatalf("expected one outbox event after replay, got %d",
			outboxCountAfterReplay)
	}
}
