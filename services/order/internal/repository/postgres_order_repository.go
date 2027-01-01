package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

const orderColumns = `
	id,
	venue_id,
	COALESCE(branch_id::TEXT, ''),
	COALESCE(table_id::TEXT, ''),
	COALESCE(table_label, ''),
	business_date,
	code,
	"type",
	status,
	payment_method,
	payment_status,
	subtotal_rial,
	total_rial,
	COALESCE(note, ''),
	COALESCE(locale, ''),
	COALESCE(guest_session_id::TEXT, ''),
	COALESCE(order_token_hash, ''),
	created_at,
	updated_at,
	expires_at`

const orderItemColumns = `
	id,
	order_id,
	venue_id,
	item_id,
	name_snapshot,
	unit_price_rial,
	quantity,
	options_snapshot,
	line_total_rial,
	COALESCE(note, '')`

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// PostgresOrderRepository stores orders in PostgreSQL.
type PostgresOrderRepository struct {
	db *pgxpool.Pool
}

func NewPostgresOrderRepository(db *pgxpool.Pool) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

// GetOrderByID reads one order by id without a venue_id filter. This is the
// documented exception in SPEC section 8 for guest GetOrder and internal
// ValidateOrderToken: callers compare the order token hash in constant time
// before returning data, and the row's own venue_id scopes its item query.
func (r *PostgresOrderRepository) GetOrderByID(
	ctx context.Context,
	orderID string,
) (model.Order, error) {
	order, err := scanOrder(r.db.QueryRow(ctx, `
		SELECT `+orderColumns+`
		FROM orders
		WHERE id = $1
	`, orderID))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, fmt.Errorf("get order by id: %w", model.ErrNotFound)
	}
	if err != nil {
		return model.Order{}, fmt.Errorf("get order by id: %w", err)
	}

	items, err := loadOrderItems(ctx, r.db, order.VenueID, order.ID)
	if err != nil {
		return model.Order{}, err
	}
	order.Items = items
	return order, nil
}

// GetOrderTokenHash reads only the stored order token hash by id for token
// validation, without loading order details or items.
func (r *PostgresOrderRepository) GetOrderTokenHash(
	ctx context.Context,
	orderID string,
) (string, error) {
	var hash string
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(order_token_hash, '')
		FROM orders
		WHERE id = $1
	`, orderID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("get order token hash: %w", model.ErrNotFound)
	}
	if err != nil {
		return "", fmt.Errorf("get order token hash: %w", err)
	}
	return hash, nil
}

// GetOrderForVenue reads one order scoped to the venue from trusted metadata.
// An order of another venue is not found.
func (r *PostgresOrderRepository) GetOrderForVenue(
	ctx context.Context,
	venueID, orderID string,
) (model.Order, error) {
	order, err := scanOrder(r.db.QueryRow(ctx, `
		SELECT `+orderColumns+`
		FROM orders
		WHERE venue_id = $1
		  AND id = $2
	`, venueID, orderID))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, fmt.Errorf("get order for venue: %w", model.ErrNotFound)
	}
	if err != nil {
		return model.Order{}, fmt.Errorf("get order for venue: %w", err)
	}

	items, err := loadOrderItems(ctx, r.db, venueID, orderID)
	if err != nil {
		return model.Order{}, err
	}
	order.Items = items
	return order, nil
}

// ListOrders returns newest-first panel orders for one venue. awaiting_payment
// orders are always excluded, regardless of the requested status filter.
func (r *PostgresOrderRepository) ListOrders(
	ctx context.Context,
	filter ListOrdersFilter,
) ([]model.Order, error) {
	query := `SELECT ` + orderColumns + `
		FROM orders
		WHERE venue_id = $1
		  AND status <> 'awaiting_payment'`
	args := []any{filter.VenueID}

	if len(filter.Statuses) > 0 {
		statuses := make([]string, len(filter.Statuses))
		for i, status := range filter.Statuses {
			statuses[i] = string(status)
		}
		args = append(args, statuses)
		query += fmt.Sprintf(" AND status = ANY($%d::TEXT[])", len(args))
	}

	if filter.BeforeCreatedAt != nil && filter.BeforeID != "" {
		args = append(args, *filter.BeforeCreatedAt, filter.BeforeID)
		query += fmt.Sprintf(
			" AND (created_at, id) < ($%d::TIMESTAMPTZ, $%d::UUID)",
			len(args)-1, len(args),
		)
	}

	args = append(args, filter.Limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("scan listed order: %w", err)
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate listed orders: %w", err)
	}

	if len(orders) == 0 {
		return orders, nil
	}

	orderIDs := make([]string, len(orders))
	for i, order := range orders {
		orderIDs[i] = order.ID
	}

	itemsByOrder, err := loadItemsForOrders(ctx, r.db, filter.VenueID, orderIDs)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		items := itemsByOrder[orders[i].ID]
		if items == nil {
			items = []model.OrderItem{}
		}
		orders[i].Items = items
	}

	return orders, nil
}

// UpdateOrderStatus moves one venue order from the expected current status to
// the next status and writes the status_changed event to the outbox in the
// same transaction. The status condition is part of the UPDATE so concurrent
// changes from the same status leave one winner and one conflict; a conflict
// writes no event.
func (r *PostgresOrderRepository) UpdateOrderStatus(
	ctx context.Context,
	venueID, orderID string,
	from, to model.OrderStatus,
	event events.Envelope,
) (time.Time, error) {
	var updatedAt time.Time
	err := db.InTx(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE orders
			SET status = $4,
			    updated_at = NOW()
			WHERE venue_id = $1
			  AND id = $2
			  AND status = $3
			RETURNING updated_at
		`, venueID, orderID, from, to).Scan(&updatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("update order status: %w", model.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("update order status: %w", err)
		}

		if err := events.AddToOutbox(ctx, tx, event); err != nil {
			return fmt.Errorf("update order status: %w", err)
		}
		return nil
	})
	if err != nil {
		return time.Time{}, err
	}
	return updatedAt, nil
}

func scanOrder(row pgx.Row) (model.Order, error) {
	var order model.Order
	var expiresAt pgtype.Timestamptz

	err := row.Scan(
		&order.ID,
		&order.VenueID,
		&order.BranchID,
		&order.TableID,
		&order.TableLabel,
		&order.BusinessDate,
		&order.Code,
		&order.Type,
		&order.Status,
		&order.PaymentMethod,
		&order.PaymentStatus,
		&order.SubtotalRial,
		&order.TotalRial,
		&order.Note,
		&order.Locale,
		&order.GuestSessionID,
		&order.OrderTokenHash,
		&order.CreatedAt,
		&order.UpdatedAt,
		&expiresAt,
	)
	if err != nil {
		return model.Order{}, err
	}

	if expiresAt.Valid {
		value := expiresAt.Time
		order.ExpiresAt = &value
	}
	return order, nil
}

func loadOrderItems(
	ctx context.Context,
	q querier,
	venueID, orderID string,
) ([]model.OrderItem, error) {
	items, err := queryOrderItems(ctx, q, `
		SELECT `+orderItemColumns+`
		FROM order_items
		WHERE venue_id = $1
		  AND order_id = $2
		ORDER BY created_at, id
	`, venueID, orderID)
	if err != nil {
		return nil, fmt.Errorf("load order items: %w", err)
	}
	return items, nil
}

func loadItemsForOrders(
	ctx context.Context,
	q querier,
	venueID string,
	orderIDs []string,
) (map[string][]model.OrderItem, error) {
	idArray := make(pgtype.FlatArray[pgtype.UUID], 0, len(orderIDs))
	for _, id := range orderIDs {
		var parsed pgtype.UUID
		if err := parsed.Scan(id); err != nil {
			return nil, fmt.Errorf("parse order id %q: %w", id, err)
		}
		idArray = append(idArray, parsed)
	}

	items, err := queryOrderItems(ctx, q, `
		SELECT `+orderItemColumns+`
		FROM order_items
		WHERE venue_id = $1
		  AND order_id = ANY($2::UUID[])
		ORDER BY created_at, id
	`, venueID, idArray)
	if err != nil {
		return nil, fmt.Errorf("load listed order items: %w", err)
	}

	byOrder := make(map[string][]model.OrderItem, len(orderIDs))
	for _, item := range items {
		byOrder[item.OrderID] = append(byOrder[item.OrderID], item)
	}
	return byOrder, nil
}

func queryOrderItems(
	ctx context.Context,
	q querier,
	query string,
	args ...any,
) ([]model.OrderItem, error) {
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.OrderItem, 0)
	for rows.Next() {
		var item model.OrderItem
		var nameSnapshot []byte
		var optionsSnapshot []byte

		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.VenueID,
			&item.ItemID,
			&nameSnapshot,
			&item.UnitPriceRial,
			&item.Quantity,
			&optionsSnapshot,
			&item.LineTotalRial,
			&item.Note,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}

		item.NameSnapshot, err = decodeNameSnapshot(nameSnapshot)
		if err != nil {
			return nil, err
		}
		item.OptionsSnapshot, err = decodeOptionsSnapshot(optionsSnapshot)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}
	return items, nil
}

func decodeNameSnapshot(data []byte) (map[string]string, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return map[string]string{}, nil
	}

	var names map[string]string
	if err := json.Unmarshal(data, &names); err != nil {
		return nil, fmt.Errorf("decode order item name snapshot: %w", err)
	}
	if names == nil {
		names = map[string]string{}
	}
	return names, nil
}

func decodeOptionsSnapshot(data []byte) ([]model.OrderItemOption, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "{}" || trimmed == "null" {
		return []model.OrderItemOption{}, nil
	}

	var options []model.OrderItemOption
	if err := json.Unmarshal(data, &options); err != nil {
		return nil, fmt.Errorf("decode order item options snapshot: %w", err)
	}
	if options == nil {
		options = []model.OrderItemOption{}
	}
	return options, nil
}
