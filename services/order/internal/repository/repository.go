package repository

import (
	"context"
	"time"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

// ListOrdersFilter holds the already validated panel list parameters. The
// service layer applies defaults and caps and decodes the cursor before it
// reaches the repository.
type ListOrdersFilter struct {
	VenueID         string
	Statuses        []model.OrderStatus
	Limit           int
	BeforeCreatedAt *time.Time
	BeforeID        string
}

// OrderRepository is the persistence contract used by the order service.
type OrderRepository interface {
	GetOrderByID(ctx context.Context, orderID string) (model.Order, error)
	GetOrderTokenHash(ctx context.Context, orderID string) (string, error)
	GetOrderForVenue(ctx context.Context, venueID, orderID string) (model.Order, error)
	ListOrders(ctx context.Context, filter ListOrdersFilter) ([]model.Order, error)
	UpdateOrderStatus(
		ctx context.Context,
		venueID, orderID string,
		from, to model.OrderStatus,
		event events.Envelope,
	) (time.Time, error)
}
