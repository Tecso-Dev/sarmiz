package handler

import (
	"context"
	"testing"

	orderv1 "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestOrderHandlerMethodsAreUnimplemented(t *testing.T) {
	t.Parallel()

	h := NewOrder()
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "CreateOrder",
			call: func() error {
				_, err := h.CreateOrder(ctx, &orderv1.CreateOrderRequest{})
				return err
			},
		},
		{
			name: "GetOrder",
			call: func() error {
				_, err := h.GetOrder(ctx, &orderv1.GetOrderRequest{})
				return err
			},
		},
		{
			name: "ListOrders",
			call: func() error {
				_, err := h.ListOrders(ctx, &orderv1.ListOrdersRequest{})
				return err
			},
		},
		{
			name: "UpdateOrderStatus",
			call: func() error {
				_, err := h.UpdateOrderStatus(ctx, &orderv1.UpdateOrderStatusRequest{})
				return err
			},
		},
		{
			name: "ValidateOrderToken",
			call: func() error {
				_, err := h.ValidateOrderToken(ctx, &orderv1.ValidateOrderTokenRequest{})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.call()
			if got := status.Code(err); got != codes.Unimplemented {
				t.Fatalf("code = %s, want %s (err: %v)", got, codes.Unimplemented, err)
			}
		})
	}
}
