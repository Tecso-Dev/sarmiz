package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	testVenueID = "11111111-1111-4111-8111-111111111111"
	testOrderID = "33333333-3333-4333-8333-333333333333"
)

type fakeOrderRepo struct {
	orderByID      model.Order
	errByID        error
	callsByID      int
	tokenHash      string
	errTokenHash   error
	callsTokenHash int
	orderForVen    model.Order
	errForVen      error
	callsForVen    int
	listOrders     []model.Order
	errList        error
	lastFilter     repository.ListOrdersFilter
	callsList      int
	updateErr      error
	updateTime     time.Time
	updateFrom     model.OrderStatus
	updateTo       model.OrderStatus
	updateEvent    events.Envelope
	callsUpdate    int
	updateCalled   bool
}

func (f *fakeOrderRepo) GetOrderByID(_ context.Context, _ string) (model.Order, error) {
	f.callsByID++
	return f.orderByID, f.errByID
}

func (f *fakeOrderRepo) GetOrderTokenHash(_ context.Context, _ string) (string, error) {
	f.callsTokenHash++
	return f.tokenHash, f.errTokenHash
}

func (f *fakeOrderRepo) GetOrderForVenue(_ context.Context, _, _ string) (model.Order, error) {
	f.callsForVen++
	return f.orderForVen, f.errForVen
}

func (f *fakeOrderRepo) ListOrders(
	_ context.Context,
	filter repository.ListOrdersFilter,
) ([]model.Order, error) {
	f.callsList++
	f.lastFilter = filter
	return f.listOrders, f.errList
}

func (f *fakeOrderRepo) UpdateOrderStatus(
	_ context.Context,
	_, _ string,
	from, to model.OrderStatus,
	event events.Envelope,
) (time.Time, error) {
	f.callsUpdate++
	f.updateCalled = true
	f.updateFrom = from
	f.updateTo = to
	f.updateEvent = event
	return f.updateTime, f.updateErr
}

func TestGetOrder(t *testing.T) {
	t.Parallel()

	baseOrder := model.Order{
		ID:             testOrderID,
		VenueID:        testVenueID,
		Status:         model.OrderStatusPending,
		OrderTokenHash: hashOrderToken("right-token"),
	}

	tests := []struct {
		name     string
		rawToken string
		repoErr  error
		wantCode codes.Code
		wantErr  bool
	}{
		{
			name:     "matching token returns order",
			rawToken: "right-token",
		},
		{
			name:     "wrong token is not found",
			rawToken: "wrong-token",
			wantErr:  true,
			wantCode: codes.NotFound,
		},
		{
			name:     "missing token is not found",
			rawToken: "",
			wantErr:  true,
			wantCode: codes.NotFound,
		},
		{
			name:     "missing order is not found",
			rawToken: "right-token",
			repoErr:  model.ErrNotFound,
			wantErr:  true,
			wantCode: codes.NotFound,
		},
		{
			name:     "unexpected repository error is passed through",
			rawToken: "right-token",
			repoErr:  errors.New("connection reset"),
			wantErr:  true,
			wantCode: codes.Unknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeOrderRepo{orderByID: baseOrder, errByID: tt.repoErr}
			svc := NewOrderService(repo)

			got, err := svc.GetOrder(context.Background(), testOrderID, tt.rawToken)
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("GetOrder error = %v", err)
				}
				if got.ID != testOrderID {
					t.Fatalf("order id = %q, want %q", got.ID, testOrderID)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error")
			}
			if code := status.Code(err); code != tt.wantCode {
				t.Fatalf("status code = %s, want %s (err: %v)", code, tt.wantCode, err)
			}
		})
	}
}

func TestValidateOrderToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rawToken string
		repoErr  error
		want     bool
		wantErr  bool
	}{
		{
			name:     "matching token is valid",
			rawToken: "right-token",
			want:     true,
		},
		{
			name:     "wrong token is invalid",
			rawToken: "wrong-token",
		},
		{
			name:     "missing token is invalid",
			rawToken: "",
		},
		{
			name:     "missing order is invalid without error",
			rawToken: "right-token",
			repoErr:  model.ErrNotFound,
		},
		{
			name:     "unexpected repository error is returned",
			rawToken: "right-token",
			repoErr:  errors.New("connection reset"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeOrderRepo{
				tokenHash:    hashOrderToken("right-token"),
				errTokenHash: tt.repoErr,
			}
			svc := NewOrderService(repo)

			got, err := svc.ValidateOrderToken(context.Background(), testOrderID, tt.rawToken)
			if repo.callsTokenHash != 1 || repo.callsByID != 0 {
				t.Fatalf("repository calls tokenHash=%d byID=%d, want 1 and 0",
					repo.callsTokenHash, repo.callsByID)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateOrderToken error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("ValidateOrderToken valid = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestListOrdersDefaultsAndLimits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		limit     int32
		wantLimit int
		wantErr   codes.Code
	}{
		{name: "zero uses default 20", limit: 0, wantLimit: defaultListLimit + 1},
		{name: "explicit limit", limit: 5, wantLimit: 6},
		{name: "max limit", limit: maxListLimit, wantLimit: maxListLimit + 1},
		{name: "negative limit", limit: -1, wantErr: codes.InvalidArgument},
		{name: "limit above max", limit: maxListLimit + 1, wantErr: codes.InvalidArgument},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeOrderRepo{}
			svc := NewOrderService(repo)

			_, err := svc.ListOrders(context.Background(), ListOrdersInput{
				VenueID: testVenueID,
				Limit:   tt.limit,
			})
			if tt.wantErr != codes.OK {
				if status.Code(err) != tt.wantErr {
					t.Fatalf("status code = %s, want %s (err: %v)", status.Code(err), tt.wantErr, err)
				}
				if repo.callsList != 0 {
					t.Fatalf("repository called %d times, want 0", repo.callsList)
				}
				return
			}
			if err != nil {
				t.Fatalf("ListOrders error = %v", err)
			}
			if repo.lastFilter.Limit != tt.wantLimit {
				t.Fatalf("repository limit = %d, want %d", repo.lastFilter.Limit, tt.wantLimit)
			}
		})
	}
}

func TestListOrdersRequiresTrustedVenue(t *testing.T) {
	t.Parallel()

	repo := &fakeOrderRepo{}
	svc := NewOrderService(repo)

	_, err := svc.ListOrders(context.Background(), ListOrdersInput{Limit: 10})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status code = %s, want %s (err: %v)", status.Code(err), codes.Unauthenticated, err)
	}
	if repo.callsList != 0 {
		t.Fatalf("repository called %d times, want 0", repo.callsList)
	}
}

func TestListOrdersStatusFilters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		raw     []string
		want    []model.OrderStatus
		wantErr codes.Code
	}{
		{
			name: "empty means all statuses",
		},
		{
			name: "several allowed statuses",
			raw:  []string{"pending", "accepted"},
			want: []model.OrderStatus{model.OrderStatusPending, model.OrderStatusAccepted},
		},
		{
			name:    "awaiting_payment is never allowed",
			raw:     []string{"awaiting_payment"},
			wantErr: codes.InvalidArgument,
		},
		{
			name:    "unknown status",
			raw:     []string{"mystery"},
			wantErr: codes.InvalidArgument,
		},
		{
			name:    "duplicate status",
			raw:     []string{"pending", "pending"},
			wantErr: codes.InvalidArgument,
		},
		{
			name:    "too many statuses",
			raw:     []string{"pending", "accepted", "preparing", "ready", "served", "cancelled", "cancelled"},
			wantErr: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeOrderRepo{}
			svc := NewOrderService(repo)

			_, err := svc.ListOrders(context.Background(), ListOrdersInput{
				VenueID:  testVenueID,
				Limit:    10,
				Statuses: tt.raw,
			})
			if tt.wantErr != codes.OK {
				if status.Code(err) != tt.wantErr {
					t.Fatalf("status code = %s, want %s (err: %v)", status.Code(err), tt.wantErr, err)
				}
				if repo.callsList != 0 {
					t.Fatalf("repository called %d times, want 0", repo.callsList)
				}
				return
			}
			if err != nil {
				t.Fatalf("ListOrders error = %v", err)
			}
			if len(repo.lastFilter.Statuses) != len(tt.want) {
				t.Fatalf("statuses = %v, want %v", repo.lastFilter.Statuses, tt.want)
			}
			for i := range tt.want {
				if repo.lastFilter.Statuses[i] != tt.want[i] {
					t.Fatalf("statuses = %v, want %v", repo.lastFilter.Statuses, tt.want)
				}
			}
		})
	}
}

func TestListOrdersCursor(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("invalid cursor is rejected before query", func(t *testing.T) {
		t.Parallel()

		repo := &fakeOrderRepo{}
		svc := NewOrderService(repo)

		_, err := svc.ListOrders(context.Background(), ListOrdersInput{
			VenueID: testVenueID,
			Limit:   10,
			Cursor:  "not-a-cursor",
		})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("status code = %s, want InvalidArgument (err: %v)", status.Code(err), err)
		}
		if repo.callsList != 0 {
			t.Fatalf("repository called %d times, want 0", repo.callsList)
		}
	})

	t.Run("valid cursor is passed to repository", func(t *testing.T) {
		t.Parallel()

		encoded := encodeListCursor(listCursor{CreatedAt: createdAt, ID: testOrderID})
		repo := &fakeOrderRepo{}
		svc := NewOrderService(repo)

		_, err := svc.ListOrders(context.Background(), ListOrdersInput{
			VenueID: testVenueID,
			Limit:   10,
			Cursor:  encoded,
		})
		if err != nil {
			t.Fatalf("ListOrders error = %v", err)
		}
		if repo.lastFilter.BeforeCreatedAt == nil ||
			!repo.lastFilter.BeforeCreatedAt.Equal(createdAt) {
			t.Fatalf("beforeCreatedAt = %v, want %v", repo.lastFilter.BeforeCreatedAt, createdAt)
		}
		if repo.lastFilter.BeforeID != testOrderID {
			t.Fatalf("beforeID = %q, want %q", repo.lastFilter.BeforeID, testOrderID)
		}
	})
}

func TestListOrdersPagination(t *testing.T) {
	t.Parallel()

	base := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	orders := []model.Order{
		{ID: "00000000-0000-4000-8000-000000000003", CreatedAt: base.Add(2 * time.Minute)},
		{ID: "00000000-0000-4000-8000-000000000002", CreatedAt: base.Add(time.Minute)},
		{ID: "00000000-0000-4000-8000-000000000001", CreatedAt: base},
	}

	t.Run("more rows than limit returns page and next cursor", func(t *testing.T) {
		t.Parallel()

		repo := &fakeOrderRepo{listOrders: orders}
		svc := NewOrderService(repo)

		result, err := svc.ListOrders(context.Background(), ListOrdersInput{
			VenueID: testVenueID,
			Limit:   2,
		})
		if err != nil {
			t.Fatalf("ListOrders error = %v", err)
		}
		if len(result.Orders) != 2 {
			t.Fatalf("orders = %d, want 2", len(result.Orders))
		}
		if result.NextCursor == "" {
			t.Fatal("expected next cursor")
		}
		cursor, err := decodeListCursor(result.NextCursor)
		if err != nil {
			t.Fatalf("decode next cursor: %v", err)
		}
		if cursor.ID != orders[1].ID || !cursor.CreatedAt.Equal(orders[1].CreatedAt) {
			t.Fatalf("cursor = %+v, want last returned order %s at %v",
				cursor, orders[1].ID, orders[1].CreatedAt)
		}
	})

	t.Run("exact page has no next cursor", func(t *testing.T) {
		t.Parallel()

		repo := &fakeOrderRepo{listOrders: orders[:2]}
		svc := NewOrderService(repo)

		result, err := svc.ListOrders(context.Background(), ListOrdersInput{
			VenueID: testVenueID,
			Limit:   2,
		})
		if err != nil {
			t.Fatalf("ListOrders error = %v", err)
		}
		if len(result.Orders) != 2 {
			t.Fatalf("orders = %d, want 2", len(result.Orders))
		}
		if result.NextCursor != "" {
			t.Fatalf("next cursor = %q, want empty", result.NextCursor)
		}
	})

	t.Run("empty result is an empty non-nil slice", func(t *testing.T) {
		t.Parallel()

		repo := &fakeOrderRepo{}
		svc := NewOrderService(repo)

		result, err := svc.ListOrders(context.Background(), ListOrdersInput{
			VenueID: testVenueID,
			Limit:   20,
		})
		if err != nil {
			t.Fatalf("ListOrders error = %v", err)
		}
		if result.Orders == nil {
			t.Fatal("orders is nil, want empty slice")
		}
		if len(result.Orders) != 0 || result.NextCursor != "" {
			t.Fatalf("result = %+v, want empty", result)
		}
	})

	t.Run("repository error is returned", func(t *testing.T) {
		t.Parallel()

		repo := &fakeOrderRepo{errList: model.ErrNotFound}
		svc := NewOrderService(repo)

		_, err := svc.ListOrders(context.Background(), ListOrdersInput{
			VenueID: testVenueID,
			Limit:   20,
		})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("status code = %s, want NotFound (err: %v)", status.Code(err), err)
		}
	})
}

func TestUpdateOrderStatus(t *testing.T) {
	t.Parallel()

	updatedAt := time.Date(2027, 1, 1, 12, 5, 0, 0, time.UTC)

	tests := []struct {
		name       string
		venueID    string
		next       model.OrderStatus
		current    model.OrderStatus
		getErr     error
		updateErr  error
		wantCode   codes.Code
		wantStatus model.OrderStatus
		wantUpdate bool
	}{
		{
			name:       "valid pending to accepted",
			venueID:    testVenueID,
			current:    model.OrderStatusPending,
			next:       model.OrderStatusAccepted,
			wantStatus: model.OrderStatusAccepted,
			wantUpdate: true,
		},
		{
			name:       "valid accepted to preparing",
			venueID:    testVenueID,
			current:    model.OrderStatusAccepted,
			next:       model.OrderStatusPreparing,
			wantStatus: model.OrderStatusPreparing,
			wantUpdate: true,
		},
		{
			name:       "valid preparing to ready",
			venueID:    testVenueID,
			current:    model.OrderStatusPreparing,
			next:       model.OrderStatusReady,
			wantStatus: model.OrderStatusReady,
			wantUpdate: true,
		},
		{
			name:       "valid ready to served",
			venueID:    testVenueID,
			current:    model.OrderStatusReady,
			next:       model.OrderStatusServed,
			wantStatus: model.OrderStatusServed,
			wantUpdate: true,
		},
		{
			name:     "missing trusted venue",
			venueID:  "",
			current:  model.OrderStatusPending,
			next:     model.OrderStatusAccepted,
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "unknown next status",
			venueID:  testVenueID,
			current:  model.OrderStatusPending,
			next:     model.OrderStatus("mystery"),
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "order not found",
			venueID:  testVenueID,
			current:  model.OrderStatusPending,
			next:     model.OrderStatusAccepted,
			getErr:   model.ErrNotFound,
			wantCode: codes.NotFound,
		},
		{
			name:     "skipping a step is rejected",
			venueID:  testVenueID,
			current:  model.OrderStatusPending,
			next:     model.OrderStatusReady,
			wantCode: codes.FailedPrecondition,
		},
		{
			name:     "payment transition is rejected",
			venueID:  testVenueID,
			current:  model.OrderStatusAwaitingPayment,
			next:     model.OrderStatusPending,
			wantCode: codes.FailedPrecondition,
		},
		{
			name:     "cancellation is rejected",
			venueID:  testVenueID,
			current:  model.OrderStatusPending,
			next:     model.OrderStatusCancelled,
			wantCode: codes.FailedPrecondition,
		},
		{
			name:     "same status is rejected",
			venueID:  testVenueID,
			current:  model.OrderStatusPending,
			next:     model.OrderStatusPending,
			wantCode: codes.FailedPrecondition,
		},
		{
			name:       "concurrent status change is conflict",
			venueID:    testVenueID,
			current:    model.OrderStatusPending,
			next:       model.OrderStatusAccepted,
			updateErr:  model.ErrConflict,
			wantCode:   codes.Aborted,
			wantUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeOrderRepo{
				orderForVen: model.Order{
					ID:      testOrderID,
					VenueID: testVenueID,
					Status:  tt.current,
				},
				errForVen:  tt.getErr,
				updateErr:  tt.updateErr,
				updateTime: updatedAt,
			}
			svc := NewOrderService(repo)

			got, err := svc.UpdateOrderStatus(
				context.Background(), tt.venueID, testOrderID, tt.next,
			)
			if repo.updateCalled != tt.wantUpdate {
				t.Fatalf("repository UpdateOrderStatus called = %v, want %v",
					repo.updateCalled, tt.wantUpdate)
			}
			if tt.wantCode != codes.OK {
				if status.Code(err) != tt.wantCode {
					t.Fatalf("status code = %s, want %s (err: %v)", status.Code(err), tt.wantCode, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("UpdateOrderStatus error = %v", err)
			}
			if repo.updateFrom != tt.current || repo.updateTo != tt.next {
				t.Fatalf("repository update %s -> %s, want %s -> %s",
					repo.updateFrom, repo.updateTo, tt.current, tt.next)
			}
			if repo.updateEvent.Type != orderStatusChangedEventType {
				t.Fatalf("event type = %q, want %q",
					repo.updateEvent.Type, orderStatusChangedEventType)
			}
			if repo.updateEvent.VenueID != testVenueID {
				t.Fatalf("event venue = %q, want %q", repo.updateEvent.VenueID, testVenueID)
			}
			var data orderStatusChangedData
			if err := json.Unmarshal(repo.updateEvent.Data, &data); err != nil {
				t.Fatalf("unmarshal event data: %v", err)
			}
			wantData := orderStatusChangedData{
				OrderID: testOrderID,
				VenueID: testVenueID,
				From:    tt.current,
				To:      tt.next,
			}
			if data != wantData {
				t.Fatalf("event data = %+v, want %+v", data, wantData)
			}
			if got.Status != tt.wantStatus {
				t.Fatalf("status = %s, want %s", got.Status, tt.wantStatus)
			}
			if !got.UpdatedAt.Equal(updatedAt) {
				t.Fatalf("updated_at = %v, want %v", got.UpdatedAt, updatedAt)
			}
		})
	}
}
