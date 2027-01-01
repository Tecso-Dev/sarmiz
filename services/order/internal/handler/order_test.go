package handler

import (
	"context"
	"testing"
	"time"

	orderv1 "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	validVenueID = "11111111-1111-4111-8111-111111111111"
	otherVenueID = "22222222-2222-4222-8222-222222222222"
	validOrderID = "33333333-3333-4333-8333-333333333333"
)

type fakeOrderService struct {
	order         model.Order
	orderErr      error
	valid         bool
	validateErr   error
	listResult    service.ListOrdersResult
	listErr       error
	updateOrder   model.Order
	updateErr     error
	gotToken      string
	gotOrderID    string
	gotVenueID    string
	gotInput      service.ListOrdersInput
	gotNext       model.OrderStatus
	callsGet      int
	callsValidate int
	callsList     int
	callsUpdate   int
}

func (f *fakeOrderService) GetOrder(
	_ context.Context,
	orderID, rawToken string,
) (model.Order, error) {
	f.callsGet++
	f.gotOrderID = orderID
	f.gotToken = rawToken
	return f.order, f.orderErr
}

func (f *fakeOrderService) ValidateOrderToken(
	_ context.Context,
	orderID, rawToken string,
) (bool, error) {
	f.callsValidate++
	f.gotOrderID = orderID
	f.gotToken = rawToken
	return f.valid, f.validateErr
}

func (f *fakeOrderService) ListOrders(
	_ context.Context,
	input service.ListOrdersInput,
) (service.ListOrdersResult, error) {
	f.callsList++
	f.gotInput = input
	return f.listResult, f.listErr
}

func (f *fakeOrderService) UpdateOrderStatus(
	_ context.Context,
	venueID, orderID string,
	next model.OrderStatus,
) (model.Order, error) {
	f.callsUpdate++
	f.gotVenueID = venueID
	f.gotOrderID = orderID
	f.gotNext = next
	return f.updateOrder, f.updateErr
}

func contextWithMetadata(pairs ...string) context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs(pairs...))
}

func outgoingContextWithMetadata(pairs ...string) context.Context {
	return metadata.NewOutgoingContext(context.Background(), metadata.Pairs(pairs...))
}

func sampleOrder() model.Order {
	expiresAt := time.Date(2027, 1, 1, 12, 15, 0, 0, time.UTC)
	return model.Order{
		ID:             validOrderID,
		VenueID:        validVenueID,
		BranchID:       "44444444-4444-4444-8444-444444444444",
		TableID:        "55555555-5555-4555-8555-555555555555",
		TableLabel:     "Table 7",
		GuestSessionID: "66666666-6666-4666-8666-666666666666",
		BusinessDate:   time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		Code:           7,
		Type:           model.OrderTypeDineIn,
		Status:         model.OrderStatusPending,
		PaymentMethod:  model.PaymentMethodOnline,
		PaymentStatus:  model.PaymentStatusUnpaid,
		SubtotalRial:   300000,
		TotalRial:      300000,
		Note:           "less sugar",
		Locale:         "fa",
		CreatedAt:      time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:      time.Date(2027, 1, 1, 12, 1, 0, 0, time.UTC),
		ExpiresAt:      &expiresAt,
		OrderTokenHash: "hash-value",
		Items: []model.OrderItem{
			{
				ID:            "77777777-7777-4777-8777-777777777777",
				ItemID:        "88888888-8888-4888-8888-888888888888",
				NameSnapshot:  map[string]string{"fa": "چای", "en": "Tea"},
				UnitPriceRial: 50000,
				Quantity:      2,
				OptionsSnapshot: []model.OrderItemOption{
					{
						OptionID:       "99999999-9999-4999-8999-999999999999",
						NameSnapshot:   map[string]string{"fa": "کم\u200cشکر"},
						PriceDeltaRial: 1000,
					},
				},
				LineTotalRial: 100000,
				Note:          "without ice",
			},
		},
	}
}

func assertOrderProto(t *testing.T, got *orderv1.Order, want model.Order) {
	t.Helper()

	if got.GetId() != want.ID || got.GetVenueId() != want.VenueID {
		t.Fatalf("order id/venue = %q/%q, want %q/%q",
			got.GetId(), got.GetVenueId(), want.ID, want.VenueID)
	}
	if got.GetBranchId() != want.BranchID {
		t.Fatalf("branch_id = %q, want %q", got.GetBranchId(), want.BranchID)
	}
	if got.GetTableId() != want.TableID {
		t.Fatalf("table_id = %q, want %q", got.GetTableId(), want.TableID)
	}
	if got.GetTableLabel() != want.TableLabel {
		t.Fatalf("table_label = %q, want %q", got.GetTableLabel(), want.TableLabel)
	}
	if got.GetCode() != int32(want.Code) {
		t.Fatalf("code = %d, want %d", got.GetCode(), want.Code)
	}
	if got.GetStatus() != string(want.Status) {
		t.Fatalf("status = %q, want %q", got.GetStatus(), want.Status)
	}
	if got.GetType() != string(want.Type) ||
		got.GetPaymentMethod() != string(want.PaymentMethod) ||
		got.GetPaymentStatus() != string(want.PaymentStatus) {
		t.Fatalf("type/payment = %q/%q/%q", got.GetType(), got.GetPaymentMethod(), got.GetPaymentStatus())
	}
	if got.GetSubtotalRial() != want.SubtotalRial || got.GetTotalRial() != want.TotalRial {
		t.Fatalf("rial totals = %d/%d, want %d/%d",
			got.GetSubtotalRial(), got.GetTotalRial(), want.SubtotalRial, want.TotalRial)
	}
	if got.GetNote() != want.Note || got.GetLocale() != want.Locale {
		t.Fatalf("note/locale = %q/%q", got.GetNote(), got.GetLocale())
	}
	if got.GetCreatedAt() == nil || !got.GetCreatedAt().AsTime().Equal(want.CreatedAt) {
		t.Fatalf("created_at = %v, want %v", got.GetCreatedAt(), want.CreatedAt)
	}
	if got.GetUpdatedAt() == nil || !got.GetUpdatedAt().AsTime().Equal(want.UpdatedAt) {
		t.Fatalf("updated_at = %v, want %v", got.GetUpdatedAt(), want.UpdatedAt)
	}
	if want.ExpiresAt == nil {
		if got.GetExpiresAt() != nil {
			t.Fatalf("expires_at = %v, want nil", got.GetExpiresAt())
		}
	} else if got.GetExpiresAt() == nil || !got.GetExpiresAt().AsTime().Equal(*want.ExpiresAt) {
		t.Fatalf("expires_at = %v, want %v", got.GetExpiresAt(), *want.ExpiresAt)
	}

	if len(got.GetItems()) != len(want.Items) {
		t.Fatalf("items = %d, want %d", len(got.GetItems()), len(want.Items))
	}
	for i, wantItem := range want.Items {
		gotItem := got.GetItems()[i]
		if gotItem.GetId() != wantItem.ID || gotItem.GetItemId() != wantItem.ItemID {
			t.Fatalf("item %d id/item = %q/%q", i, gotItem.GetId(), gotItem.GetItemId())
		}
		if gotItem.GetNameSnapshot()["fa"] != wantItem.NameSnapshot["fa"] {
			t.Fatalf("item %d name = %v, want %v",
				i, gotItem.GetNameSnapshot(), wantItem.NameSnapshot)
		}
		if gotItem.GetUnitPriceRial() != wantItem.UnitPriceRial ||
			gotItem.GetQuantity() != wantItem.Quantity ||
			gotItem.GetLineTotalRial() != wantItem.LineTotalRial ||
			gotItem.GetNote() != wantItem.Note {
			t.Fatalf("item %d fields = %+v, want %+v", i, gotItem, wantItem)
		}
		if len(gotItem.GetOptionsSnapshot()) != len(wantItem.OptionsSnapshot) {
			t.Fatalf("item %d options = %d, want %d",
				i, len(gotItem.GetOptionsSnapshot()), len(wantItem.OptionsSnapshot))
		}
		for j, wantOption := range wantItem.OptionsSnapshot {
			gotOption := gotItem.GetOptionsSnapshot()[j]
			if gotOption.GetOptionId() != wantOption.OptionID ||
				gotOption.GetNameSnapshot()["fa"] != wantOption.NameSnapshot["fa"] ||
				gotOption.GetPriceDeltaRial() != wantOption.PriceDeltaRial {
				t.Fatalf("item %d option %d = %+v, want %+v", i, j, gotOption, wantOption)
			}
		}
	}
}

func TestOrderHandlerCreateOrderIsUnimplemented(t *testing.T) {
	t.Parallel()

	h := NewOrder(&fakeOrderService{})
	_, err := h.CreateOrder(context.Background(), &orderv1.CreateOrderRequest{})
	if got := status.Code(err); got != codes.Unimplemented {
		t.Fatalf("code = %s, want %s (err: %v)", got, codes.Unimplemented, err)
	}
}

func TestOrderHandlerGetOrder(t *testing.T) {
	t.Parallel()

	order := sampleOrder()

	t.Run("reads token metadata and converts order", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{order: order}
		h := NewOrder(svc)

		resp, err := h.GetOrder(
			contextWithMetadata("x-order-token", "secret-token"),
			&orderv1.GetOrderRequest{OrderId: validOrderID},
		)
		if err != nil {
			t.Fatalf("GetOrder error = %v", err)
		}
		if svc.gotOrderID != validOrderID || svc.gotToken != "secret-token" {
			t.Fatalf("service got order=%q token=%q", svc.gotOrderID, svc.gotToken)
		}
		assertOrderProto(t, resp.GetOrder(), order)
	})

	t.Run("missing token metadata reaches service as empty", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{orderErr: status.Error(codes.NotFound, "not_found")}
		h := NewOrder(svc)

		_, err := h.GetOrder(
			context.Background(),
			&orderv1.GetOrderRequest{OrderId: validOrderID},
		)
		if status.Code(err) != codes.NotFound {
			t.Fatalf("code = %s, want NotFound (err: %v)", status.Code(err), err)
		}
		if svc.gotToken != "" {
			t.Fatalf("service token = %q, want empty", svc.gotToken)
		}
	})

	t.Run("service error uses safe message", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{orderErr: status.Error(codes.NotFound, "secret detail")}
		h := NewOrder(svc)

		_, err := h.GetOrder(
			contextWithMetadata("x-order-token", "wrong-token"),
			&orderv1.GetOrderRequest{OrderId: validOrderID},
		)
		if status.Code(err) != codes.NotFound {
			t.Fatalf("code = %s, want NotFound (err: %v)", status.Code(err), err)
		}
		if status.Convert(err).Message() != "not_found" {
			t.Fatalf("message = %q, want not_found", status.Convert(err).Message())
		}
	})
}

func TestOrderHandlerValidateOrderToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		token     string
		valid     bool
		svcErr    error
		wantValid bool
		wantCode  codes.Code
	}{
		{name: "valid token", token: "secret-token", valid: true, wantValid: true},
		{name: "invalid token", token: "wrong-token", valid: false, wantValid: false},
		{name: "missing token", token: "", valid: false, wantValid: false},
		{
			name:     "service error is mapped",
			token:    "secret-token",
			svcErr:   status.Error(codes.Internal, "internal error"),
			wantCode: codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := &fakeOrderService{valid: tt.valid, validateErr: tt.svcErr}
			h := NewOrder(svc)

			ctx := context.Background()
			if tt.token != "" {
				ctx = contextWithMetadata("x-order-token", tt.token)
			}

			resp, err := h.ValidateOrderToken(
				ctx, &orderv1.ValidateOrderTokenRequest{OrderId: validOrderID},
			)
			if svc.gotOrderID != validOrderID || svc.gotToken != tt.token {
				t.Fatalf("service got order=%q token=%q, want order=%q token=%q",
					svc.gotOrderID, svc.gotToken, validOrderID, tt.token)
			}
			if tt.wantCode != codes.OK {
				if status.Code(err) != tt.wantCode {
					t.Fatalf("code = %s, want %s (err: %v)", status.Code(err), tt.wantCode, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateOrderToken error = %v", err)
			}
			if resp.GetValid() != tt.wantValid {
				t.Fatalf("valid = %v, want %v", resp.GetValid(), tt.wantValid)
			}
		})
	}
}

func TestOrderHandlerListOrders(t *testing.T) {
	t.Parallel()

	order := sampleOrder()

	t.Run("trusted venue scopes list and response converts", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{
			listResult: service.ListOrdersResult{
				Orders:     []model.Order{order},
				NextCursor: "next-page",
			},
		}
		h := NewOrder(svc)

		resp, err := h.ListOrders(
			contextWithMetadata("x-venue-id", validVenueID),
			&orderv1.ListOrdersRequest{
				VenueId: validVenueID,
				Limit:   10,
				Cursor:  "current-cursor",
				Status:  []string{"pending", "accepted"},
			},
		)
		if err != nil {
			t.Fatalf("ListOrders error = %v", err)
		}
		wantInput := service.ListOrdersInput{
			VenueID:  validVenueID,
			Limit:    10,
			Cursor:   "current-cursor",
			Statuses: []string{"pending", "accepted"},
		}
		if svc.gotInput.VenueID != wantInput.VenueID ||
			svc.gotInput.Limit != wantInput.Limit ||
			svc.gotInput.Cursor != wantInput.Cursor ||
			len(svc.gotInput.Statuses) != 2 ||
			svc.gotInput.Statuses[0] != "pending" ||
			svc.gotInput.Statuses[1] != "accepted" {
			t.Fatalf("service input = +%v, want +%v", svc.gotInput, wantInput)
		}
		if resp.GetNextCursor() != "next-page" {
			t.Fatalf("next_cursor = %q, want next-page", resp.GetNextCursor())
		}
		if len(resp.GetItems()) != 1 {
			t.Fatalf("items = %d, want 1", len(resp.GetItems()))
		}
		assertOrderProto(t, resp.GetItems()[0], order)
	})

	t.Run("missing trusted venue is unauthenticated", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{}
		h := NewOrder(svc)

		_, err := h.ListOrders(
			context.Background(),
			&orderv1.ListOrdersRequest{VenueId: validVenueID},
		)
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("code = %s, want Unauthenticated (err: %v)", status.Code(err), err)
		}
		if svc.callsList != 0 {
			t.Fatalf("service called %d times, want 0", svc.callsList)
		}
	})

	t.Run("venue mismatch is not found", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{}
		h := NewOrder(svc)

		_, err := h.ListOrders(
			contextWithMetadata("x-venue-id", otherVenueID),
			&orderv1.ListOrdersRequest{VenueId: validVenueID},
		)
		if status.Code(err) != codes.NotFound {
			t.Fatalf("code = %s, want NotFound (err: %v)", status.Code(err), err)
		}
		if svc.callsList != 0 {
			t.Fatalf("service called %d times, want 0", svc.callsList)
		}
	})

	t.Run("duplicate trusted venue header is unauthenticated", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{}
		h := NewOrder(svc)

		ctx := metadata.NewIncomingContext(context.Background(), metadata.MD{
			"x-venue-id": {validVenueID, otherVenueID},
		})
		_, err := h.ListOrders(ctx, &orderv1.ListOrdersRequest{VenueId: validVenueID})
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("code = %s, want Unauthenticated (err: %v)", status.Code(err), err)
		}
	})

	t.Run("service error is mapped", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{listErr: status.Error(codes.InvalidArgument, "validation_failed")}
		h := NewOrder(svc)

		_, err := h.ListOrders(
			contextWithMetadata("x-venue-id", validVenueID),
			&orderv1.ListOrdersRequest{VenueId: validVenueID},
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("code = %s, want InvalidArgument (err: %v)", status.Code(err), err)
		}
	})
}

func TestOrderHandlerUpdateOrderStatus(t *testing.T) {
	t.Parallel()

	order := sampleOrder()
	order.Status = model.OrderStatusAccepted

	t.Run("trusted venue scopes update and response converts", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{updateOrder: order}
		h := NewOrder(svc)

		resp, err := h.UpdateOrderStatus(
			contextWithMetadata("x-venue-id", validVenueID),
			&orderv1.UpdateOrderStatusRequest{
				VenueId: validVenueID,
				OrderId: validOrderID,
				Status:  "accepted",
			},
		)
		if err != nil {
			t.Fatalf("UpdateOrderStatus error = %v", err)
		}
		if svc.gotVenueID != validVenueID ||
			svc.gotOrderID != validOrderID ||
			svc.gotNext != model.OrderStatusAccepted {
			t.Fatalf("service got venue=%q order=%q status=%q",
				svc.gotVenueID, svc.gotOrderID, svc.gotNext)
		}
		assertOrderProto(t, resp.GetOrder(), order)
	})

	t.Run("missing trusted venue is unauthenticated", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{}
		h := NewOrder(svc)

		_, err := h.UpdateOrderStatus(
			context.Background(),
			&orderv1.UpdateOrderStatusRequest{
				VenueId: validVenueID,
				OrderId: validOrderID,
				Status:  "accepted",
			},
		)
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("code = %s, want Unauthenticated (err: %v)", status.Code(err), err)
		}
		if svc.callsUpdate != 0 {
			t.Fatalf("service called %d times, want 0", svc.callsUpdate)
		}
	})

	t.Run("venue mismatch is not found", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{}
		h := NewOrder(svc)

		_, err := h.UpdateOrderStatus(
			contextWithMetadata("x-venue-id", otherVenueID),
			&orderv1.UpdateOrderStatusRequest{
				VenueId: validVenueID,
				OrderId: validOrderID,
				Status:  "accepted",
			},
		)
		if status.Code(err) != codes.NotFound {
			t.Fatalf("code = %s, want NotFound (err: %v)", status.Code(err), err)
		}
		if svc.callsUpdate != 0 {
			t.Fatalf("service called %d times, want 0", svc.callsUpdate)
		}
	})

	t.Run("service error is mapped", func(t *testing.T) {
		t.Parallel()

		svc := &fakeOrderService{updateErr: status.Error(codes.FailedPrecondition, "failed_precondition")}
		h := NewOrder(svc)

		_, err := h.UpdateOrderStatus(
			contextWithMetadata("x-venue-id", validVenueID),
			&orderv1.UpdateOrderStatusRequest{
				VenueId: validVenueID,
				OrderId: validOrderID,
				Status:  "ready",
			},
		)
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("code = %s, want FailedPrecondition (err: %v)", status.Code(err), err)
		}
	})
}

func TestOrderHandlerMetadataOverRealServer(t *testing.T) {
	t.Parallel()

	order := sampleOrder()
	svc := &fakeOrderService{
		order:       order,
		valid:       true,
		listResult:  service.ListOrdersResult{Orders: []model.Order{order}, NextCursor: "next"},
		updateOrder: order,
	}
	client := startOrderServer(t, svc)
	ctx := outgoingContextWithMetadata(
		"x-venue-id", validVenueID,
		"x-order-token", "secret-token",
	)

	listed, err := client.ListOrders(ctx, &orderv1.ListOrdersRequest{
		VenueId: validVenueID,
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("ListOrders error = %v", err)
	}
	if svc.gotInput.VenueID != validVenueID || svc.gotInput.Limit != 10 {
		t.Fatalf("service input = %+v", svc.gotInput)
	}
	if len(listed.GetItems()) != 1 || listed.GetNextCursor() != "next" {
		t.Fatalf("ListOrders response = %+v", listed)
	}

	got, err := client.GetOrder(ctx, &orderv1.GetOrderRequest{OrderId: validOrderID})
	if err != nil {
		t.Fatalf("GetOrder error = %v", err)
	}
	if svc.gotToken != "secret-token" || got.GetOrder().GetId() != validOrderID {
		t.Fatalf("GetOrder got token=%q order=%q", svc.gotToken, got.GetOrder().GetId())
	}

	validated, err := client.ValidateOrderToken(
		ctx, &orderv1.ValidateOrderTokenRequest{OrderId: validOrderID},
	)
	if err != nil {
		t.Fatalf("ValidateOrderToken error = %v", err)
	}
	if !validated.GetValid() {
		t.Fatal("ValidateOrderToken valid = false, want true")
	}

	updated, err := client.UpdateOrderStatus(ctx, &orderv1.UpdateOrderStatusRequest{
		VenueId: validVenueID,
		OrderId: validOrderID,
		Status:  "accepted",
	})
	if err != nil {
		t.Fatalf("UpdateOrderStatus error = %v", err)
	}
	if svc.gotNext != model.OrderStatusAccepted || updated.GetOrder().GetId() != validOrderID {
		t.Fatalf("UpdateOrderStatus got next=%q order=%q",
			svc.gotNext, updated.GetOrder().GetId())
	}

	_, err = client.ListOrders(ctx, &orderv1.ListOrdersRequest{VenueId: otherVenueID})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("venue mismatch code = %s, want NotFound (err: %v)", status.Code(err), err)
	}
}

func TestOrderHandlerMapsServiceErrorsOverRealServer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		svc      *fakeOrderService
		call     func(context.Context, orderv1.OrderServiceClient) error
		wantCode codes.Code
	}{
		{
			name: "get order not found",
			svc:  &fakeOrderService{orderErr: status.Error(codes.NotFound, "not_found")},
			call: func(ctx context.Context, c orderv1.OrderServiceClient) error {
				_, err := c.GetOrder(ctx, &orderv1.GetOrderRequest{OrderId: validOrderID})
				return err
			},
			wantCode: codes.NotFound,
		},
		{
			name: "update invalid transition",
			svc: &fakeOrderService{
				updateErr: status.Error(codes.FailedPrecondition, "failed_precondition"),
			},
			call: func(ctx context.Context, c orderv1.OrderServiceClient) error {
				_, err := c.UpdateOrderStatus(ctx, &orderv1.UpdateOrderStatusRequest{
					VenueId: validVenueID,
					OrderId: validOrderID,
					Status:  "ready",
				})
				return err
			},
			wantCode: codes.FailedPrecondition,
		},
		{
			name: "list without trusted venue",
			svc:  &fakeOrderService{},
			call: func(ctx context.Context, c orderv1.OrderServiceClient) error {
				_, err := c.ListOrders(ctx, &orderv1.ListOrdersRequest{VenueId: validVenueID})
				return err
			},
			wantCode: codes.Unauthenticated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := startOrderServer(t, tt.svc)
			ctx := context.Background()
			if tt.name != "list without trusted venue" {
				ctx = outgoingContextWithMetadata(
					"x-venue-id", validVenueID,
					"x-order-token", "some-token",
				)
			}

			err := tt.call(ctx, client)
			if status.Code(err) != tt.wantCode {
				t.Fatalf("code = %s, want %s (err: %v)", status.Code(err), tt.wantCode, err)
			}
			wantMessage := map[codes.Code]string{
				codes.NotFound:           "not_found",
				codes.FailedPrecondition: "failed_precondition",
				codes.Unauthenticated:    "unauthenticated",
			}[tt.wantCode]
			if status.Convert(err).Message() != wantMessage {
				t.Fatalf("message = %q, want %q", status.Convert(err).Message(), wantMessage)
			}
		})
	}
}
