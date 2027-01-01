// Package handler contains the gRPC handlers of the order service. Handlers
// translate requests, read trusted metadata and call the service layer; they
// hold no business rules.
package handler

import (
	"context"
	"strings"
	"time"

	orderv1 "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1"
	kiterrors "github.com/Tecso-Dev/sarmiz/libs/go/kit/errors"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	metadataVenueID    = "x-venue-id"
	metadataOrderToken = "x-order-token"
)

// OrderService is the subset of the order service layer the handler calls.
// The handler depends on this interface so tests can replace it with a fake.
type OrderService interface {
	GetOrder(ctx context.Context, orderID, rawToken string) (model.Order, error)
	ValidateOrderToken(ctx context.Context, orderID, rawToken string) (bool, error)
	ListOrders(ctx context.Context, input service.ListOrdersInput) (service.ListOrdersResult, error)
	UpdateOrderStatus(
		ctx context.Context,
		venueID, orderID string,
		next model.OrderStatus,
	) (model.Order, error)
}

// OrderHandler implements OrderService. CreateOrder stays unimplemented until
// W2-ORD-1; the embedded unimplemented server returns codes.Unimplemented for
// it and for any method not overridden here.
type OrderHandler struct {
	orderv1.UnimplementedOrderServiceServer
	svc OrderService
}

// NewOrder returns an OrderHandler backed by svc.
func NewOrder(svc OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// GetOrder returns one order to its guest after the service compares the
// order token hash in constant time. The raw token only travels in trusted
// metadata x-order-token, never in the request message or URL.
func (h *OrderHandler) GetOrder(
	ctx context.Context,
	req *orderv1.GetOrderRequest,
) (*orderv1.GetOrderResponse, error) {
	order, err := h.svc.GetOrder(ctx, req.GetOrderId(), metadataValue(ctx, metadataOrderToken))
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}
	return &orderv1.GetOrderResponse{Order: orderToProto(order)}, nil
}

// ValidateOrderToken answers whether the trusted x-order-token metadata
// matches the stored hash of the order. An unknown order is simply invalid.
func (h *OrderHandler) ValidateOrderToken(
	ctx context.Context,
	req *orderv1.ValidateOrderTokenRequest,
) (*orderv1.ValidateOrderTokenResponse, error) {
	valid, err := h.svc.ValidateOrderToken(
		ctx, req.GetOrderId(), metadataValue(ctx, metadataOrderToken),
	)
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}
	return &orderv1.ValidateOrderTokenResponse{Valid: valid}, nil
}

// ListOrders returns panel orders for the venue in trusted x-venue-id
// metadata. awaiting_payment is never listed; the service applies the status
// filter, limit and cursor rules.
func (h *OrderHandler) ListOrders(
	ctx context.Context,
	req *orderv1.ListOrdersRequest,
) (*orderv1.ListOrdersResponse, error) {
	venueID, err := trustedVenue(ctx, req.GetVenueId())
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}

	result, err := h.svc.ListOrders(ctx, service.ListOrdersInput{
		VenueID:  venueID,
		Limit:    req.GetLimit(),
		Cursor:   req.GetCursor(),
		Statuses: req.GetStatus(),
	})
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}

	items := make([]*orderv1.Order, len(result.Orders))
	for i, order := range result.Orders {
		items[i] = orderToProto(order)
	}
	return &orderv1.ListOrdersResponse{
		Items:      items,
		NextCursor: result.NextCursor,
	}, nil
}

// UpdateOrderStatus moves one panel order along the staff status chain. The
// venue from trusted metadata scopes the update; the service enforces the
// transition table and the optimistic status condition.
func (h *OrderHandler) UpdateOrderStatus(
	ctx context.Context,
	req *orderv1.UpdateOrderStatusRequest,
) (*orderv1.UpdateOrderStatusResponse, error) {
	venueID, err := trustedVenue(ctx, req.GetVenueId())
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}

	order, err := h.svc.UpdateOrderStatus(
		ctx, venueID, req.GetOrderId(), model.OrderStatus(req.GetStatus()),
	)
	if err != nil {
		return nil, kiterrors.ToGRPC(err)
	}
	return &orderv1.UpdateOrderStatusResponse{Order: orderToProto(order)}, nil
}

// metadataValue returns the single trimmed value of a metadata key, or an
// empty string when the key is missing or repeated.
func metadataValue(ctx context.Context, key string) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get(key)
	if len(values) != 1 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

// trustedVenue reads the venue id from trusted metadata x-venue-id. Missing
// metadata is unauthenticated; a request venue id that differs from the
// trusted one hides the resource as not_found (SPEC venue isolation).
func trustedVenue(ctx context.Context, requestedVenueID string) (string, error) {
	venueID := metadataValue(ctx, metadataVenueID)
	if venueID == "" {
		return "", status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if requestedVenueID != venueID {
		return "", status.Error(codes.NotFound, "not_found")
	}
	return venueID, nil
}

func orderToProto(order model.Order) *orderv1.Order {
	pb := &orderv1.Order{
		Id:            order.ID,
		VenueId:       order.VenueID,
		TableLabel:    order.TableLabel,
		Code:          int32(order.Code),
		Type:          string(order.Type),
		Status:        string(order.Status),
		PaymentMethod: string(order.PaymentMethod),
		PaymentStatus: string(order.PaymentStatus),
		SubtotalRial:  order.SubtotalRial,
		TotalRial:     order.TotalRial,
		Note:          order.Note,
		Locale:        order.Locale,
		CreatedAt:     timestampOrNil(order.CreatedAt),
		UpdatedAt:     timestampOrNil(order.UpdatedAt),
		ExpiresAt:     timestampPtrOrNil(order.ExpiresAt),
	}
	if order.BranchID != "" {
		branchID := order.BranchID
		pb.BranchId = &branchID
	}
	if order.TableID != "" {
		tableID := order.TableID
		pb.TableId = &tableID
	}

	pb.Items = make([]*orderv1.OrderItem, len(order.Items))
	for i, item := range order.Items {
		pbItem := &orderv1.OrderItem{
			Id:            item.ID,
			ItemId:        item.ItemID,
			NameSnapshot:  item.NameSnapshot,
			UnitPriceRial: item.UnitPriceRial,
			Quantity:      item.Quantity,
			LineTotalRial: item.LineTotalRial,
			Note:          item.Note,
		}
		pbItem.OptionsSnapshot = make([]*orderv1.OrderItemOption, len(item.OptionsSnapshot))
		for j, option := range item.OptionsSnapshot {
			pbItem.OptionsSnapshot[j] = &orderv1.OrderItemOption{
				OptionId:       option.OptionID,
				NameSnapshot:   option.NameSnapshot,
				PriceDeltaRial: option.PriceDeltaRial,
			}
		}
		pb.Items[i] = pbItem
	}
	return pb
}

func timestampOrNil(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

func timestampPtrOrNil(t *time.Time) *timestamppb.Timestamp {
	if t == nil || t.IsZero() {
		return nil
	}
	return timestamppb.New(*t)
}
