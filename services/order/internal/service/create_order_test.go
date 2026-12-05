package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/domain"
)

type fakeCatalog struct {
	items       map[string]CatalogItem
	err         error
	calls       int
	gotDeadline bool
	deadline    time.Time
	callStarted time.Time
}

func (f *fakeCatalog) GetItems(
	ctx context.Context,
	venueID string,
	itemIDs []string,
) (map[string]CatalogItem, error) {
	f.calls++
	f.callStarted = time.Now()
	f.deadline, f.gotDeadline = ctx.Deadline()
	return f.items, f.err
}

type fakeOrderRepository struct {
	called      bool
	order       domain.Order
	replay      bool
	lookupFound bool
	lookupErr   error
	lookupOrder domain.Order
}

func (f *fakeOrderRepository) FindIdempotent(
	ctx context.Context,
	order domain.Order,
) (RepositoryCreateResult, bool, error) {
	if f.lookupErr != nil {
		return RepositoryCreateResult{}, false, f.lookupErr
	}
	if !f.lookupFound {
		return RepositoryCreateResult{}, false, nil
	}

	return RepositoryCreateResult{
		Order:   f.lookupOrder,
		Created: false,
	}, true, nil
}

func (f *fakeOrderRepository) Create(
	ctx context.Context,
	order domain.Order,
	items []domain.OrderItem,
) (RepositoryCreateResult, error) {
	f.called = true
	f.order = order
	return RepositoryCreateResult{
		Order:   order,
		Created: !f.replay,
	}, nil
}

func validCreateOrderInput() CreateOrderInput {
	return CreateOrderInput{
		VenueID:       "venue-1",
		BranchID:      "branch-1",
		TableID:       "table-1",
		TableLabel:    "1",
		Type:          domain.OrderTypeDineIn,
		PaymentMethod: domain.PaymentMethodCounter,
		Items: []CreateOrderItemInput{
			{
				ItemID:   "item-1",
				Quantity: 1,
			},
		},
	}
}

func TestCreateOrderCatalogGetsTwoSecondDeadline(t *testing.T) {
	catalog := &fakeCatalog{
		items: map[string]CatalogItem{
			"item-1": {
				ID:            "item-1",
				NameSnapshot:  map[string]string{"fa": "غذای آزمایشی"},
				UnitPriceRial: 10000,
			},
		},
	}
	repo := &fakeOrderRepository{}
	svc := NewCreateOrderService(catalog, repo)

	_, err := svc.Create(context.Background(), validCreateOrderInput())
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}

	if !catalog.gotDeadline {
		t.Fatal("Catalog context must have a deadline")
	}

	remaining := time.Until(catalog.deadline)
	if remaining <= 0 || remaining > 2*time.Second {
		t.Fatalf("Catalog deadline must be within 2 seconds; remaining: %v", remaining)
	}

	if catalog.deadline.Sub(catalog.callStarted) > 2*time.Second {
		t.Fatal("Catalog deadline exceeds 2 seconds from Catalog call")
	}
}

func TestCreateOrderCatalogErrorDoesNotCreateOrder(t *testing.T) {
	catalogErr := errors.New("catalog unavailable")
	catalog := &fakeCatalog{err: catalogErr}
	repo := &fakeOrderRepository{}
	svc := NewCreateOrderService(catalog, repo)

	_, err := svc.Create(context.Background(), validCreateOrderInput())
	if !errors.Is(err, catalogErr) {
		t.Fatalf("expected wrapped catalog error, got: %v", err)
	}

	if repo.called {
		t.Fatal("Repository must not be called when Catalog fails")
	}
}

func TestCreateOrderCatalogDeadlineExceededDoesNotCreateOrder(t *testing.T) {
	catalog := &fakeCatalog{err: context.DeadlineExceeded}
	repo := &fakeOrderRepository{}
	svc := NewCreateOrderService(catalog, repo)

	_, err := svc.Create(context.Background(), validCreateOrderInput())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded error, got: %v", err)
	}

	if repo.called {
		t.Fatal("Repository must not be called when Catalog times out")
	}
}

func TestCreateOrderReturnsTokenAndStoresOnlyItsHash(t *testing.T) {
	catalog := &fakeCatalog{
		items: map[string]CatalogItem{
			"item-1": {
				ID:            "item-1",
				NameSnapshot:  map[string]string{"fa": "غذای آزمایشی"},
				UnitPriceRial: 10000,
			},
		},
	}
	repo := &fakeOrderRepository{}
	svc := NewCreateOrderService(catalog, repo)

	result, err := svc.Create(context.Background(), validCreateOrderInput())
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}

	if result.OrderToken == "" {
		t.Fatal("new order must return an order token")
	}

	tokenBytes, err := base64.RawURLEncoding.DecodeString(result.OrderToken)
	if err != nil {
		t.Fatalf("order token is not valid base64url: %v", err)
	}
	if len(tokenBytes) != 16 {
		t.Fatalf("order token must contain 16 random bytes; got %d", len(tokenBytes))
	}

	hash := sha256.Sum256([]byte(result.OrderToken))
	expectedHash := hex.EncodeToString(hash[:])
	if repo.order.OrderTokenHash != expectedHash {
		t.Fatal("repository must receive the SHA-256 hash of the returned token")
	}
	if repo.order.OrderTokenHash == result.OrderToken {
		t.Fatal("raw token must not be stored in the order")
	}
}

func TestCreateOrderOnlineExpiresAfterFifteenMinutes(t *testing.T) {
	fixedNow := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	catalog := &fakeCatalog{
		items: map[string]CatalogItem{
			"item-1": {
				ID:            "item-1",
				NameSnapshot:  map[string]string{"fa": "غذای آزمایشی"},
				UnitPriceRial: 10000,
			},
		},
	}
	repo := &fakeOrderRepository{}
	svc := NewCreateOrderService(catalog, repo)
	svc.now = func() time.Time { return fixedNow }

	input := validCreateOrderInput()
	input.PaymentMethod = domain.PaymentMethodOnline

	result, err := svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}

	if result.Order.Status != domain.OrderStatusAwaitingPayment {
		t.Fatalf("expected awaiting_payment status, got %q", result.Order.Status)
	}
	if result.Order.ExpiresAt == nil {
		t.Fatal("online order must have an expiration time")
	}

	expected := fixedNow.Add(15 * time.Minute)
	if !result.Order.ExpiresAt.Equal(expected) {
		t.Fatalf("expected expiration %v, got %v", expected, *result.Order.ExpiresAt)
	}
	if repo.order.ExpiresAt == nil || !repo.order.ExpiresAt.Equal(expected) {
		t.Fatal("repository must receive the order expiration time")
	}
}

func TestCreateOrderReplayDoesNotReturnToken(t *testing.T) {
	catalog := &fakeCatalog{
		items: map[string]CatalogItem{
			"item-1": {
				ID:            "item-1",
				NameSnapshot:  map[string]string{"fa": "غذای آزمایشی"},
				UnitPriceRial: 10000,
			},
		},
	}
	repo := &fakeOrderRepository{replay: true}
	svc := NewCreateOrderService(catalog, repo)

	result, err := svc.Create(context.Background(), validCreateOrderInput())
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}
	if result.OrderToken != "" {
		t.Fatal("idempotency replay must not return an order token")
	}
}

func TestCreateOrderReplaySucceedsWhenCatalogIsUnavailable(t *testing.T) {
	catalog := &fakeCatalog{
		err: errors.New("catalog unavailable"),
	}
	repo := &fakeOrderRepository{
		lookupFound: true,
		lookupOrder: domain.Order{
			ID:      "existing-order",
			VenueID: "venue-1",
			Code:    7,
		},
	}
	svc := NewCreateOrderService(catalog, repo)

	input := validCreateOrderInput()
	input.IdempotencyKey = "same-request-key"

	result, err := svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("replaying an existing order must succeed when Catalog is unavailable: %v", err)
	}

	if result.Order.ID != "existing-order" {
		t.Fatalf("expected existing order ID, got %q", result.Order.ID)
	}
	if result.Order.Code != 7 {
		t.Fatalf("expected existing order code 7, got %d", result.Order.Code)
	}
	if result.OrderToken != "" {
		t.Fatal("replaying an existing order must not return a new order token")
	}
	if catalog.calls != 0 {
		t.Fatalf("Catalog must not be called for an existing idempotency key; got %d calls", catalog.calls)
	}
}
