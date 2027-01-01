package service

import (
	"fmt"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

const (
	orderCreatedEventType       = "sarmiz.order.order.created"
	orderStatusChangedEventType = "sarmiz.order.order.status_changed"
)

// orderStatusChangedData is the data payload of sarmiz.order.order.status_changed
// (SPEC section 6.3).
type orderStatusChangedData struct {
	OrderID string            `json:"order_id"`
	VenueID string            `json:"venue_id"`
	From    model.OrderStatus `json:"from"`
	To      model.OrderStatus `json:"to"`
}

// orderCreatedData is the order summary payload of
// sarmiz.order.order.created (SPEC section 6.3). Options and line notes are
// left out because panels reload the full order from the API.
type orderCreatedData struct {
	OrderID      string             `json:"order_id"`
	VenueID      string             `json:"venue_id"`
	Code         int64              `json:"code"`
	TableLabel   string             `json:"table_label"`
	Status       model.OrderStatus  `json:"status"`
	SubtotalRial int64              `json:"subtotal_rial"`
	TotalRial    int64              `json:"total_rial"`
	Lines        []orderCreatedLine `json:"lines"`
}

type orderCreatedLine struct {
	ItemID        string            `json:"item_id"`
	NameSnapshot  map[string]string `json:"name_snapshot"`
	Quantity      int32             `json:"quantity"`
	UnitPriceRial int64             `json:"unit_price_rial"`
	LineTotalRial int64             `json:"line_total_rial"`
}

func orderStatusChangedEvent(
	order model.Order,
	from, to model.OrderStatus,
) (events.Envelope, error) {
	event, err := events.New(orderStatusChangedEventType, order.VenueID, orderStatusChangedData{
		OrderID: order.ID,
		VenueID: order.VenueID,
		From:    from,
		To:      to,
	})
	if err != nil {
		return events.Envelope{}, fmt.Errorf("build order status changed event: %w", err)
	}
	return event, nil
}

// orderCreatedEvent builds the event CreateOrder writes in its transaction.
// The builder is exercised by the schema test now and wired into CreateOrder
// with the W2-ORD-1 rework.
func orderCreatedEvent(order model.Order) (events.Envelope, error) {
	lines := make([]orderCreatedLine, 0, len(order.Items))
	for _, item := range order.Items {
		lines = append(lines, orderCreatedLine{
			ItemID:        item.ItemID,
			NameSnapshot:  item.NameSnapshot,
			Quantity:      item.Quantity,
			UnitPriceRial: item.UnitPriceRial,
			LineTotalRial: item.LineTotalRial,
		})
	}

	event, err := events.New(orderCreatedEventType, order.VenueID, orderCreatedData{
		OrderID:      order.ID,
		VenueID:      order.VenueID,
		Code:         order.Code,
		TableLabel:   order.TableLabel,
		Status:       order.Status,
		SubtotalRial: order.SubtotalRial,
		TotalRial:    order.TotalRial,
		Lines:        lines,
	})
	if err != nil {
		return events.Envelope{}, fmt.Errorf("build order created event: %w", err)
	}
	return event, nil
}
