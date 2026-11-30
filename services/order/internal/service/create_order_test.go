package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/domain"
)

type fakeCatalog struct {
	items       map[string]CatalogItem
	err         error
	gotDeadline bool
	deadline    time.Time
	callStarted time.Time
}

func (f *fakeCatalog) GetItems(
	ctx context.Context,
	venueID string,
	itemIDs []string,
) (map[string]CatalogItem, error) {
	f.callStarted = time.Now()
	f.deadline, f.gotDeadline = ctx.Deadline()
	return f.items, f.err
}

type fakeOrderRepository struct {
	called bool
}

func (f *fakeOrderRepository) Create(
	ctx context.Context,
	order domain.Order,
	items []domain.OrderItem,
) (domain.Order, error) {
	f.called = true
	return order, nil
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
