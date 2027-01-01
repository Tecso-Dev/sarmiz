package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/repository"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// ListOrdersInput carries the validated request fields and the trusted venue
// id from gateway metadata.
type ListOrdersInput struct {
	VenueID  string
	Limit    int32
	Cursor   string
	Statuses []string
}

type ListOrdersResult struct {
	Orders     []model.Order
	NextCursor string
}

// OrderService holds the order use cases. It depends on the repository
// through an interface so unit tests can replace it with a fake.
type OrderService struct {
	repo repository.OrderRepository
}

func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// GetOrder returns one order to its guest after a constant-time comparison of
// the order token hash. A missing order and a wrong or missing token share the
// same not_found answer so ids cannot be probed.
func (s *OrderService) GetOrder(
	ctx context.Context,
	orderID, rawToken string,
) (model.Order, error) {
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return model.Order{}, translateError(fmt.Errorf("get order: %w", err))
	}
	if !orderTokenMatches(rawToken, order.OrderTokenHash) {
		return model.Order{}, translateError(fmt.Errorf("get order: %w", model.ErrNotFound))
	}
	return order, nil
}

// ValidateOrderToken answers whether rawToken matches the stored hash of the
// order. A missing order is simply not valid, not an error, so gateway can
// turn valid=false into not_found.
func (s *OrderService) ValidateOrderToken(
	ctx context.Context,
	orderID, rawToken string,
) (bool, error) {
	storedHash, err := s.repo.GetOrderTokenHash(ctx, orderID)
	if errors.Is(err, model.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, translateError(fmt.Errorf("validate order token: %w", err))
	}
	return orderTokenMatches(rawToken, storedHash), nil
}

// ListOrders returns a venue-scoped page of panel orders. awaiting_payment is
// always excluded, limit defaults to 20 and is capped at 100, and the opaque
// cursor encodes the last returned (created_at, id).
func (s *OrderService) ListOrders(
	ctx context.Context,
	input ListOrdersInput,
) (ListOrdersResult, error) {
	if input.VenueID == "" {
		return ListOrdersResult{}, translateError(
			fmt.Errorf("list orders: %w", model.ErrUnauthenticated),
		)
	}

	limit := int(input.Limit)
	if limit < 0 || limit > maxListLimit {
		return ListOrdersResult{}, translateError(fmt.Errorf(
			"list orders: limit must be between 0 and %d: %w",
			maxListLimit, model.ErrInvalidArgument,
		))
	}
	if limit == 0 {
		limit = defaultListLimit
	}

	statuses, err := parseListStatuses(input.Statuses)
	if err != nil {
		return ListOrdersResult{}, translateError(fmt.Errorf("list orders: %w", err))
	}

	var beforeCreatedAt *time.Time
	beforeID := ""
	if input.Cursor != "" {
		cursor, err := decodeListCursor(input.Cursor)
		if err != nil {
			return ListOrdersResult{}, translateError(fmt.Errorf("list orders: %w", err))
		}
		createdAt := cursor.CreatedAt
		beforeCreatedAt = &createdAt
		beforeID = cursor.ID
	}

	orders, err := s.repo.ListOrders(ctx, repository.ListOrdersFilter{
		VenueID:         input.VenueID,
		Statuses:        statuses,
		Limit:           limit + 1,
		BeforeCreatedAt: beforeCreatedAt,
		BeforeID:        beforeID,
	})
	if err != nil {
		return ListOrdersResult{}, translateError(fmt.Errorf("list orders: %w", err))
	}

	nextCursor := ""
	if len(orders) > limit {
		orders = orders[:limit]
		last := orders[len(orders)-1]
		nextCursor = encodeListCursor(listCursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID,
		})
	}
	if orders == nil {
		orders = []model.Order{}
	}

	return ListOrdersResult{Orders: orders, NextCursor: nextCursor}, nil
}

// UpdateOrderStatus moves a venue order along the staff chain only. The
// repository UPDATE is conditional on the status read here, so a concurrent
// change from the same status yields a conflict.
func (s *OrderService) UpdateOrderStatus(
	ctx context.Context,
	venueID, orderID string,
	next model.OrderStatus,
) (model.Order, error) {
	if venueID == "" {
		return model.Order{}, translateError(
			fmt.Errorf("update order status: %w", model.ErrUnauthenticated),
		)
	}
	if !isKnownOrderStatus(next) {
		return model.Order{}, translateError(fmt.Errorf(
			"update order status: unknown next order status %q: %w",
			next, model.ErrInvalidArgument,
		))
	}

	order, err := s.repo.GetOrderForVenue(ctx, venueID, orderID)
	if err != nil {
		return model.Order{}, translateError(fmt.Errorf("update order status: %w", err))
	}

	current := order.Status
	if err := ChangeOrderStatusByStaff(&order, next); err != nil {
		return model.Order{}, translateError(fmt.Errorf("update order status: %w", err))
	}

	event, err := orderStatusChangedEvent(order, current, next)
	if err != nil {
		return model.Order{}, translateError(fmt.Errorf("update order status: %w", err))
	}

	updatedAt, err := s.repo.UpdateOrderStatus(ctx, venueID, orderID, current, next, event)
	if err != nil {
		return model.Order{}, translateError(fmt.Errorf("update order status: %w", err))
	}
	order.UpdatedAt = updatedAt
	return order, nil
}

func parseListStatuses(raw []string) ([]model.OrderStatus, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) > 6 {
		return nil, fmt.Errorf("%w: too many status filters", model.ErrInvalidArgument)
	}

	statuses := make([]model.OrderStatus, 0, len(raw))
	seen := make(map[model.OrderStatus]struct{}, len(raw))
	for _, value := range raw {
		status := model.OrderStatus(value)
		if status == model.OrderStatusAwaitingPayment || !isKnownOrderStatus(status) {
			return nil, fmt.Errorf("%w: status filter %q is not allowed", model.ErrInvalidArgument, value)
		}
		if _, exists := seen[status]; exists {
			return nil, fmt.Errorf("%w: duplicate status filter %q", model.ErrInvalidArgument, value)
		}
		seen[status] = struct{}{}
		statuses = append(statuses, status)
	}
	return statuses, nil
}
