package repository_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/propagation"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/repository"
)

const (
	venueA = "11111111-1111-4111-8111-111111111111"
	venueB = "22222222-2222-4222-8222-222222222222"
	itemID = "33333333-3333-4333-8333-333333333333"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	connString := os.Getenv("TEST_DATABASE_URL")
	if connString == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	ctx := context.Background()

	id := newUUID(t)
	schema := "order_test_" + strings.ReplaceAll(id, "-", "")

	admin, err := pgxpool.New(ctx, connString)
	if err != nil {
		t.Fatalf("connect admin pool: %v", err)
	}
	t.Cleanup(admin.Close)

	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop schema: %v", err)
		}
	})

	migration, err := os.ReadFile("../../migrations/00001_create_order_tables.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, _, _ := strings.Cut(string(migration), "-- +goose Down")
	up = strings.TrimPrefix(up, "-- +goose Up")

	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect test pool: %v", err)
	}
	// Cleanups run last in, first out: this pool closes before the drop.
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, up); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	return pool
}

func newUUID(t *testing.T) string {
	t.Helper()

	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatalf("generate uuid: %v", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	dst := make([]byte, 36)
	hex.Encode(dst, b[:4])
	dst[8] = '-'
	hex.Encode(dst[9:13], b[4:6])
	dst[13] = '-'
	hex.Encode(dst[14:18], b[6:8])
	dst[18] = '-'
	hex.Encode(dst[19:23], b[8:10])
	dst[23] = '-'
	hex.Encode(dst[24:], b[10:])
	return string(dst)
}

func insertOrder(t *testing.T, pool *pgxpool.Pool, order model.Order) string {
	t.Helper()

	if order.ID == "" {
		order.ID = newUUID(t)
	}
	if order.Type == "" {
		order.Type = model.OrderTypeDineIn
	}
	if order.PaymentMethod == "" {
		order.PaymentMethod = model.PaymentMethodCounter
	}
	if order.PaymentStatus == "" {
		order.PaymentStatus = model.PaymentStatusUnpaid
	}
	if order.BusinessDate.IsZero() {
		order.BusinessDate = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	}
	if order.UpdatedAt.IsZero() {
		order.UpdatedAt = order.CreatedAt
	}

	_, err := pool.Exec(context.Background(), `
		INSERT INTO orders (
			id, venue_id, branch_id, table_id, table_label,
			business_date, code, "type", status, payment_method,
			payment_status, subtotal_rial, total_rial, note, locale,
			guest_session_id, order_token_hash, expires_at,
			created_at, updated_at
		)
		VALUES (
			$1::UUID, $2::UUID, NULLIF($3, '')::UUID, NULLIF($4, '')::UUID, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15,
			NULLIF($16, '')::UUID, NULLIF($17, ''), $18,
			$19, $20
		)
	`,
		order.ID, order.VenueID, order.BranchID, order.TableID, order.TableLabel,
		order.BusinessDate, order.Code, order.Type, order.Status, order.PaymentMethod,
		order.PaymentStatus, order.SubtotalRial, order.TotalRial, order.Note, order.Locale,
		order.GuestSessionID, order.OrderTokenHash, order.ExpiresAt,
		order.CreatedAt, order.UpdatedAt,
	)
	if err != nil {
		t.Fatalf("insert order: %v", err)
	}
	return order.ID
}

func insertItem(
	t *testing.T, pool *pgxpool.Pool, orderID, venueID, itemID string,
	nameSnapshot, optionsSnapshot string, unitPrice int64, quantity int32,
) {
	t.Helper()

	_, err := pool.Exec(context.Background(), `
		INSERT INTO order_items (
			order_id, venue_id, item_id, name_snapshot,
			unit_price_rial, quantity, options_snapshot, line_total_rial, note
		)
		VALUES (
			$1::UUID, $2::UUID, $3::UUID, $4::JSONB,
			$5, $6, $7::JSONB, $8, ''
		)
	`, orderID, venueID, itemID, nameSnapshot, unitPrice, quantity,
		optionsSnapshot, unitPrice*int64(quantity))
	if err != nil {
		t.Fatalf("insert order item: %v", err)
	}
}

func TestIntegrationListOrdersFiltersVenueAndStatus(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	base := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	statuses := []model.OrderStatus{
		model.OrderStatusPending,
		model.OrderStatusAccepted,
		model.OrderStatusServed,
		model.OrderStatusAwaitingPayment,
		model.OrderStatusCancelled,
	}
	for i, status := range statuses {
		insertOrder(t, pool, model.Order{
			VenueID:      venueA,
			Code:         int64(i + 1),
			Status:       status,
			SubtotalRial: 1000,
			TotalRial:    1000,
			TableLabel:   "Table 1",
			Locale:       "fa",
			CreatedAt:    base.Add(time.Duration(i) * time.Minute),
		})
	}
	insertOrder(t, pool, model.Order{
		VenueID:      venueB,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 2000,
		TotalRial:    2000,
		CreatedAt:    base.Add(10 * time.Minute),
	})

	all, err := repo.ListOrders(ctx, repository.ListOrdersFilter{
		VenueID: venueA,
		Limit:   20,
	})
	if err != nil {
		t.Fatalf("ListOrders all: %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("all orders = %d, want 4 (awaiting_payment and other venue excluded)", len(all))
	}
	wantAll := []model.OrderStatus{
		model.OrderStatusCancelled,
		model.OrderStatusServed,
		model.OrderStatusAccepted,
		model.OrderStatusPending,
	}
	for i, want := range wantAll {
		if all[i].Status != want {
			t.Errorf("all[%d].Status = %s, want %s", i, all[i].Status, want)
		}
		if all[i].VenueID != venueA {
			t.Errorf("all[%d].VenueID = %s, want venue A", i, all[i].VenueID)
		}
	}

	filtered, err := repo.ListOrders(ctx, repository.ListOrdersFilter{
		VenueID:  venueA,
		Statuses: []model.OrderStatus{model.OrderStatusPending, model.OrderStatusAccepted},
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("ListOrders filtered: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("filtered orders = %d, want 2", len(filtered))
	}
	if filtered[0].Status != model.OrderStatusAccepted || filtered[1].Status != model.OrderStatusPending {
		t.Errorf("filtered statuses = [%s %s], want [accepted pending]",
			filtered[0].Status, filtered[1].Status)
	}

	awaiting, err := repo.ListOrders(ctx, repository.ListOrdersFilter{
		VenueID:  venueA,
		Statuses: []model.OrderStatus{model.OrderStatusAwaitingPayment},
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("ListOrders awaiting_payment: %v", err)
	}
	if len(awaiting) != 0 {
		t.Fatalf("awaiting_payment orders = %d, want 0", len(awaiting))
	}
}

func TestIntegrationListOrdersCursorPagination(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	base := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	ids := []string{
		"00000000-0000-4000-8000-000000000001",
		"00000000-0000-4000-8000-000000000002",
		"00000000-0000-4000-8000-000000000003",
		"00000000-0000-4000-8000-000000000004",
		"00000000-0000-4000-8000-000000000005",
	}
	createdAt := []time.Time{
		base,
		base.Add(time.Minute),
		base.Add(2 * time.Minute),
		base.Add(2 * time.Minute), // same timestamp as id ...03 to test the id tie-breaker
		base.Add(3 * time.Minute),
	}
	for i, id := range ids {
		insertOrder(t, pool, model.Order{
			ID:           id,
			VenueID:      venueA,
			Code:         int64(i + 1),
			Status:       model.OrderStatusPending,
			SubtotalRial: 100,
			TotalRial:    100,
			CreatedAt:    createdAt[i],
		})
	}

	wantOrder := []string{ids[4], ids[3], ids[2], ids[1], ids[0]}
	var got []string
	var beforeCreatedAt *time.Time
	beforeID := ""

	for page := 0; page < 4; page++ {
		orders, err := repo.ListOrders(ctx, repository.ListOrdersFilter{
			VenueID:         venueA,
			Limit:           2,
			BeforeCreatedAt: beforeCreatedAt,
			BeforeID:        beforeID,
		})
		if err != nil {
			t.Fatalf("ListOrders page %d: %v", page, err)
		}
		for _, order := range orders {
			got = append(got, order.ID)
		}
		if len(orders) == 0 {
			break
		}
		last := orders[len(orders)-1]
		beforeCreatedAt = &last.CreatedAt
		beforeID = last.ID
	}

	if len(got) != len(wantOrder) {
		t.Fatalf("paged ids = %v, want %v", got, wantOrder)
	}
	for i := range wantOrder {
		if got[i] != wantOrder[i] {
			t.Fatalf("paged ids = %v, want %v", got, wantOrder)
		}
	}
}

func TestIntegrationGetOrderLoadsItemsAndTokenHash(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	expiresAt := time.Date(2027, 1, 1, 12, 15, 0, 0, time.UTC)
	orderID := insertOrder(t, pool, model.Order{
		VenueID:        venueA,
		BranchID:       "44444444-4444-4444-8444-444444444444",
		TableID:        "55555555-5555-4555-8555-555555555555",
		TableLabel:     "Table 7",
		GuestSessionID: "66666666-6666-4666-8666-666666666666",
		Code:           7,
		Status:         model.OrderStatusAwaitingPayment,
		PaymentMethod:  model.PaymentMethodOnline,
		SubtotalRial:   300000,
		TotalRial:      300000,
		Note:           "less sugar",
		Locale:         "fa",
		OrderTokenHash: "hash-value",
		ExpiresAt:      &expiresAt,
		CreatedAt:      time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
	})

	insertItem(t, pool, orderID, venueA, itemID,
		`{"fa":"چای","en":"Tea"}`,
		`[{"option_id":"77777777-7777-4777-8777-777777777777","name_snapshot":{"fa":"کم\u200cشکر"},"price_delta_rial":1000}]`,
		50000, 2)
	insertItem(t, pool, orderID, venueA, "88888888-8888-4888-8888-888888888888",
		`{"fa":"قهوه"}`, `{}`, 200000, 1)

	got, err := repo.GetOrderByID(ctx, orderID)
	if err != nil {
		t.Fatalf("GetOrderByID: %v", err)
	}
	if got.OrderTokenHash != "hash-value" {
		t.Errorf("OrderTokenHash = %q, want hash-value", got.OrderTokenHash)
	}
	if got.GuestSessionID != "66666666-6666-4666-8666-666666666666" {
		t.Errorf("GuestSessionID = %q", got.GuestSessionID)
	}
	if got.ExpiresAt == nil || !got.ExpiresAt.Equal(expiresAt) {
		t.Errorf("ExpiresAt = %v, want %v", got.ExpiresAt, expiresAt)
	}
	if got.BranchID != "44444444-4444-4444-8444-444444444444" {
		t.Errorf("BranchID = %q", got.BranchID)
	}
	if got.TableID != "55555555-5555-4555-8555-555555555555" {
		t.Errorf("TableID = %q", got.TableID)
	}
	if len(got.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(got.Items))
	}
	if len(got.Items[0].OptionsSnapshot) != 1 {
		t.Fatalf("options = %d, want 1", len(got.Items[0].OptionsSnapshot))
	}
	option := got.Items[0].OptionsSnapshot[0]
	if option.OptionID != "77777777-7777-4777-8777-777777777777" ||
		option.NameSnapshot["fa"] != "کم\u200cشکر" || option.PriceDeltaRial != 1000 {
		t.Errorf("option = %+v", option)
	}
	if len(got.Items[1].OptionsSnapshot) != 0 {
		t.Errorf("legacy {} options = %d, want 0", len(got.Items[1].OptionsSnapshot))
	}

	storedHash, err := repo.GetOrderTokenHash(ctx, orderID)
	if err != nil {
		t.Fatalf("GetOrderTokenHash: %v", err)
	}
	if storedHash != "hash-value" {
		t.Errorf("GetOrderTokenHash = %q, want hash-value", storedHash)
	}
	if _, err := repo.GetOrderTokenHash(ctx, newUUID(t)); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("GetOrderTokenHash missing error = %v, want ErrNotFound", err)
	}

	sameVenue, err := repo.GetOrderForVenue(ctx, venueA, orderID)
	if err != nil {
		t.Fatalf("GetOrderForVenue own venue: %v", err)
	}
	if sameVenue.ID != orderID || len(sameVenue.Items) != 2 {
		t.Errorf("GetOrderForVenue result = %+v", sameVenue)
	}

	if _, err := repo.GetOrderForVenue(ctx, venueB, orderID); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("GetOrderForVenue other venue error = %v, want ErrNotFound", err)
	}
	if _, err := repo.GetOrderByID(ctx, newUUID(t)); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("GetOrderByID missing error = %v, want ErrNotFound", err)
	}
}

func TestIntegrationListOrdersLoadsItems(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueA,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 100000,
		TotalRial:    100000,
	})
	insertItem(t, pool, orderID, venueA, itemID,
		`{"fa":"چای"}`,
		`[{"option_id":"77777777-7777-4777-8777-777777777777","name_snapshot":{"fa":"کم\u200cشکر"},"price_delta_rial":1000}]`,
		50000, 2)

	orders, err := repo.ListOrders(ctx, repository.ListOrdersFilter{VenueID: venueA, Limit: 20})
	if err != nil {
		t.Fatalf("ListOrders: %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("orders = %d, want 1", len(orders))
	}
	if len(orders[0].Items) != 1 {
		t.Fatalf("items = %d, want 1", len(orders[0].Items))
	}
	if len(orders[0].Items[0].OptionsSnapshot) != 1 {
		t.Fatalf("options = %d, want 1", len(orders[0].Items[0].OptionsSnapshot))
	}
}

func statusChangedEvent(
	t *testing.T,
	venueID, orderID string,
	from, to model.OrderStatus,
) events.Envelope {
	t.Helper()

	event, err := events.New("sarmiz.order.order.status_changed", venueID, map[string]any{
		"order_id": orderID,
		"venue_id": venueID,
		"from":     from,
		"to":       to,
	})
	if err != nil {
		t.Fatalf("build status changed event: %v", err)
	}
	return event
}

func countOutbox(t *testing.T, pool *pgxpool.Pool, venueID string) int {
	t.Helper()

	var count int
	if err := pool.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM outbox WHERE venue_id = $1", venueID,
	).Scan(&count); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	return count
}

func TestIntegrationUpdateOrderStatusConditionalUpdate(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	created := time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)
	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueA,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 100,
		TotalRial:    100,
		CreatedAt:    created,
		UpdatedAt:    created,
	})

	event := statusChangedEvent(t, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted)
	updatedAt, err := repo.UpdateOrderStatus(
		ctx, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted, event,
	)
	if err != nil {
		t.Fatalf("first UpdateOrderStatus: %v", err)
	}
	if !updatedAt.After(created) {
		t.Errorf("updated_at = %v, want after %v", updatedAt, created)
	}

	var status string
	if err := pool.QueryRow(ctx,
		"SELECT status FROM orders WHERE id = $1", orderID,
	).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != string(model.OrderStatusAccepted) {
		t.Fatalf("status = %q, want accepted", status)
	}

	var subject string
	var payload []byte
	if err := pool.QueryRow(ctx, `
		SELECT subject, payload
		FROM outbox
		WHERE venue_id = $1
	`, venueA).Scan(&subject, &payload); err != nil {
		t.Fatalf("read outbox row: %v", err)
	}
	if subject != "sarmiz.order.order.status_changed" {
		t.Fatalf("outbox subject = %q, want status_changed", subject)
	}
	var document struct {
		Type string `json:"type"`
		Data struct {
			OrderID string `json:"order_id"`
			VenueID string `json:"venue_id"`
			From    string `json:"from"`
			To      string `json:"to"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatalf("unmarshal outbox payload: %v", err)
	}
	if document.Type != subject || document.Data.OrderID != orderID ||
		document.Data.VenueID != venueA || document.Data.From != "pending" ||
		document.Data.To != "accepted" {
		t.Fatalf("outbox payload = %+v, want pending -> accepted for %s", document, orderID)
	}

	_, err = repo.UpdateOrderStatus(
		ctx, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted, event,
	)
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("second UpdateOrderStatus error = %v, want ErrConflict", err)
	}
	if got := countOutbox(t, pool, venueA); got != 1 {
		t.Fatalf("outbox rows after conflict = %d, want 1", got)
	}
}

func TestIntegrationUpdateOrderStatusRollsBackWhenOutboxFails(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueA,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 100,
		TotalRial:    100,
	})

	invalidEvent := events.Envelope{
		ID:      "not-a-uuid",
		Type:    "sarmiz.order.order.status_changed",
		Version: 1,
		VenueID: venueA,
		Time:    time.Now().UTC(),
		Data:    json.RawMessage(`{}`),
	}
	if _, err := repo.UpdateOrderStatus(
		ctx, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted, invalidEvent,
	); err == nil {
		t.Fatal("UpdateOrderStatus error = nil, want outbox validation error")
	}

	var status string
	if err := pool.QueryRow(ctx,
		"SELECT status FROM orders WHERE id = $1", orderID,
	).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != string(model.OrderStatusPending) {
		t.Fatalf("status = %q, want pending after rollback", status)
	}
	if got := countOutbox(t, pool, venueA); got != 0 {
		t.Fatalf("outbox rows after rollback = %d, want 0", got)
	}
}

func TestIntegrationUpdateOrderStatusWritesTraceparentToOutbox(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)

	const traceparent = "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"
	ctx := propagation.TraceContext{}.Extract(
		context.Background(),
		propagation.MapCarrier{"traceparent": traceparent},
	)

	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueA,
		Code:         1,
		Status:       model.OrderStatusPreparing,
		SubtotalRial: 100,
		TotalRial:    100,
	})
	event := statusChangedEvent(t, venueA, orderID, model.OrderStatusPreparing, model.OrderStatusReady)

	if _, err := repo.UpdateOrderStatus(
		ctx, venueA, orderID, model.OrderStatusPreparing, model.OrderStatusReady, event,
	); err != nil {
		t.Fatalf("UpdateOrderStatus: %v", err)
	}

	var payload []byte
	if err := pool.QueryRow(ctx,
		"SELECT payload FROM outbox WHERE venue_id = $1", venueA,
	).Scan(&payload); err != nil {
		t.Fatalf("read outbox payload: %v", err)
	}
	var document struct {
		Traceparent string `json:"traceparent"`
	}
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatalf("unmarshal outbox payload: %v", err)
	}
	if document.Traceparent != traceparent {
		t.Fatalf("traceparent = %q, want %q", document.Traceparent, traceparent)
	}
}

func TestIntegrationUpdateOrderStatusConcurrentConflict(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueA,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 100,
		TotalRial:    100,
	})
	statusEvents := []events.Envelope{
		statusChangedEvent(t, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted),
		statusChangedEvent(t, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted),
	}

	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := repo.UpdateOrderStatus(
				ctx, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted,
				statusEvents[i],
			)
			results <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	var successes, conflicts int
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, model.ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes = %d, conflicts = %d, want 1 and 1", successes, conflicts)
	}

	var status string
	if err := pool.QueryRow(ctx,
		"SELECT status FROM orders WHERE id = $1", orderID,
	).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != string(model.OrderStatusAccepted) {
		t.Fatalf("final status = %q, want accepted", status)
	}
	if got := countOutbox(t, pool, venueA); got != 1 {
		t.Fatalf("outbox rows = %d, want 1", got)
	}
}

func TestIntegrationUpdateOrderStatusOtherVenueIsNotUpdated(t *testing.T) {
	t.Parallel()

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueB,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 100,
		TotalRial:    100,
	})

	event := statusChangedEvent(t, venueB, orderID, model.OrderStatusPending, model.OrderStatusAccepted)
	_, err := repo.UpdateOrderStatus(
		ctx, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted, event,
	)
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("other venue update error = %v, want ErrConflict", err)
	}

	var status string
	if err := pool.QueryRow(ctx,
		"SELECT status FROM orders WHERE id = $1", orderID,
	).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != string(model.OrderStatusPending) {
		t.Fatalf("other venue order status changed to %q", status)
	}
	if got := countOutbox(t, pool, venueB); got != 0 {
		t.Fatalf("other venue outbox rows = %d, want 0", got)
	}
}

func TestIntegrationRelayPublishesStatusChangedEvent(t *testing.T) {
	natsURL := os.Getenv("TEST_NATS_URL")
	if natsURL == "" {
		t.Skip("TEST_NATS_URL is not set; skipping NATS integration test")
	}

	pool := testPool(t)
	repo := repository.NewPostgresOrderRepository(pool)
	ctx := context.Background()

	orderID := insertOrder(t, pool, model.Order{
		VenueID:      venueA,
		Code:         1,
		Status:       model.OrderStatusPending,
		SubtotalRial: 100,
		TotalRial:    100,
	})
	event := statusChangedEvent(t, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted)
	if _, err := repo.UpdateOrderStatus(
		ctx, venueA, orderID, model.OrderStatusPending, model.OrderStatusAccepted, event,
	); err != nil {
		t.Fatalf("UpdateOrderStatus: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	publisher := events.NewNatsPublisher(natsURL, logger)
	publisher.Start(ctx)
	t.Cleanup(publisher.Close)

	deadline := time.Now().Add(10 * time.Second)
	for !publisher.Ready() {
		if time.Now().After(deadline) {
			t.Fatal("NATS publisher did not become ready")
		}
		time.Sleep(20 * time.Millisecond)
	}

	relay := events.NewRelay(pool, publisher, logger)
	sent, err := relay.PublishBatch(ctx)
	if err != nil {
		t.Fatalf("PublishBatch: %v", err)
	}
	if sent != 1 {
		t.Fatalf("published = %d, want 1", sent)
	}

	var sentAt *time.Time
	if err := pool.QueryRow(ctx,
		"SELECT sent_at FROM outbox WHERE venue_id = $1", venueA,
	).Scan(&sentAt); err != nil {
		t.Fatalf("read outbox sent_at: %v", err)
	}
	if sentAt == nil {
		t.Fatal("outbox row is not marked sent after publish")
	}
}
