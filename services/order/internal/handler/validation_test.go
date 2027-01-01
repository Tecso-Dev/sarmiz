package handler

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	orderv1 "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/grpcserver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const (
	validUUID1 = "550e8400-e29b-41d4-a716-446655440000"
	validUUID2 = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
)

func startOrderServer(t *testing.T, svc OrderService) orderv1.OrderServiceClient {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := grpcserver.New(logger)
	orderv1.RegisterOrderServiceServer(srv, NewOrder(svc))

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///"+lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return orderv1.NewOrderServiceClient(conn)
}

func validCreateOrderRequest() *orderv1.CreateOrderRequest {
	return &orderv1.CreateOrderRequest{
		QrToken:       "qr-token-1",
		PaymentMethod: "counter",
		Locale:        "fa",
		Items: []*orderv1.OrderItemInput{
			{
				ItemId:   validUUID1,
				Quantity: 1,
			},
		},
	}
}

func fieldPath(v *validate.Violation) string {
	var b strings.Builder
	for _, element := range v.GetField().GetElements() {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(element.GetFieldName())
		if _, ok := element.GetSubscript().(*validate.FieldPathElement_Index); ok {
			fmt.Fprintf(&b, "[%d]", element.GetIndex())
		}
	}
	return b.String()
}

func findViolation(t *testing.T, err error, wantField, wantRule string) {
	t.Helper()

	details := status.Convert(err).Details()
	if len(details) != 1 {
		t.Fatalf("status details = %d, want 1 (err: %v)", len(details), err)
	}
	violations, ok := details[0].(*validate.Violations)
	if !ok {
		t.Fatalf("detail type = %T, want *validate.Violations", details[0])
	}

	var got []string
	for _, v := range violations.GetViolations() {
		path, rule := fieldPath(v), v.GetRuleId()
		if path == wantField && rule == wantRule {
			return
		}
		got = append(got, path+" ("+rule+")")
	}
	t.Fatalf("no violation for %s (%s); got %v (err: %v)", wantField, wantRule, got, err)
}

func TestOrderServiceValidatesRequestsBeforeHandler(t *testing.T) {
	t.Parallel()

	client := startOrderServer(t, &fakeOrderService{})

	tooManyItems := make([]*orderv1.OrderItemInput, 51)
	for i := range tooManyItems {
		tooManyItems[i] = &orderv1.OrderItemInput{ItemId: validUUID1, Quantity: 1}
	}

	tests := []struct {
		name      string
		call      func(context.Context) error
		wantField string
		wantRule  string
	}{
		{
			name: "bad UUID",
			call: func(ctx context.Context) error {
				_, err := client.GetOrder(ctx, &orderv1.GetOrderRequest{OrderId: "not-a-uuid"})
				return err
			},
			wantField: "order_id",
			wantRule:  "string.uuid",
		},
		{
			name: "quantity below range",
			call: func(ctx context.Context) error {
				req := validCreateOrderRequest()
				req.Items[0].Quantity = 0
				_, err := client.CreateOrder(ctx, req)
				return err
			},
			wantField: "items[0].quantity",
			wantRule:  "int32.gte_lte",
		},
		{
			name: "quantity above range",
			call: func(ctx context.Context) error {
				req := validCreateOrderRequest()
				req.Items[0].Quantity = 100
				_, err := client.CreateOrder(ctx, req)
				return err
			},
			wantField: "items[0].quantity",
			wantRule:  "int32.gte_lte",
		},
		{
			name: "too many items",
			call: func(ctx context.Context) error {
				req := validCreateOrderRequest()
				req.Items = tooManyItems
				_, err := client.CreateOrder(ctx, req)
				return err
			},
			wantField: "items",
			wantRule:  "repeated.max_items",
		},
		{
			name: "duplicate option ids",
			call: func(ctx context.Context) error {
				req := validCreateOrderRequest()
				req.Items[0].OptionIds = []string{validUUID2, validUUID2}
				_, err := client.CreateOrder(ctx, req)
				return err
			},
			wantField: "items[0].option_ids",
			wantRule:  "repeated.unique",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.call(context.Background())
			if got := status.Code(err); got != codes.InvalidArgument {
				t.Fatalf("status code = %s, want %s (err: %v)", got, codes.InvalidArgument, err)
			}
			findViolation(t, err, tt.wantField, tt.wantRule)
		})
	}
}

func TestOrderServicePassesValidRequestToHandler(t *testing.T) {
	t.Parallel()

	client := startOrderServer(t, &fakeOrderService{})
	_, err := client.CreateOrder(context.Background(), validCreateOrderRequest())

	// The handler is still the unimplemented skeleton, so a valid request
	// reaching it proves validation let the request through.
	if got := status.Code(err); got != codes.Unimplemented {
		t.Fatalf("status code = %s, want %s (err: %v)", got, codes.Unimplemented, err)
	}
}
