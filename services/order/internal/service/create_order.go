package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/domain"
)

type CreateOrderItemInput struct {
	ItemID   string
	Quantity int32
	Note     string
}

type CreateOrderInput struct {
	VenueID       string
	BranchID      string
	TableID       string
	TableLabel    string
	Type          domain.OrderType
	PaymentMethod domain.PaymentMethod
	Note          string
	Locale        string

	IdempotencyKey string

	Items []CreateOrderItemInput
}

type CatalogItem struct {
	ID            string
	NameSnapshot  map[string]string
	UnitPriceRial int64
}

type Catalog interface {
	GetItems(
		ctx context.Context,
		venueID string,
		itemIDs []string,
	) (map[string]CatalogItem, error)
}

type CreateOrderResult struct {
	Order      domain.Order
	OrderToken string
}

type RepositoryCreateResult struct {
	Order   domain.Order
	Created bool
}

type OrderRepository interface {
	FindIdempotent(
		ctx context.Context,
		order domain.Order,
	) (RepositoryCreateResult, bool, error)
	Create(
		ctx context.Context,
		order domain.Order,
		items []domain.OrderItem,
	) (RepositoryCreateResult, error)
}

type CreateOrderService struct {
	catalog Catalog
	repo    OrderRepository
	now     func() time.Time
}

func NewCreateOrderService(
	catalog Catalog,
	repo OrderRepository,
) *CreateOrderService {
	return &CreateOrderService{
		catalog: catalog,
		repo:    repo,
		now:     time.Now,
	}
}

func hashCreateOrderRequest(input CreateOrderInput) (string, error) {
	type hashItem struct {
		ItemID   string `json:"item_id"`
		Quantity int32  `json:"quantity"`
		Note     string `json:"note"`
	}

	type hashRequest struct {
		VenueID       string     `json:"venue_id"`
		BranchID      string     `json:"branch_id"`
		TableID       string     `json:"table_id"`
		TableLabel    string     `json:"table_label"`
		Type          string     `json:"type"`
		PaymentMethod string     `json:"payment_method"`
		Note          string     `json:"note"`
		Locale        string     `json:"locale"`
		Items         []hashItem `json:"items"`
	}

	canonical := hashRequest{
		VenueID:       input.VenueID,
		BranchID:      input.BranchID,
		TableID:       input.TableID,
		TableLabel:    input.TableLabel,
		Type:          string(input.Type),
		PaymentMethod: string(input.PaymentMethod),
		Note:          input.Note,
		Locale:        input.Locale,
		Items:         make([]hashItem, 0, len(input.Items)),
	}

	for _, item := range input.Items {
		canonical.Items = append(canonical.Items, hashItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Note:     item.Note,
		})
	}

	data, err := json.Marshal(canonical)
	if err != nil {
		return "", fmt.Errorf("marshal idempotency request: %w", err)
	}

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (s *CreateOrderService) Create(
	ctx context.Context,
	input CreateOrderInput,
) (CreateOrderResult, error) {
	if input.VenueID == "" {
		return CreateOrderResult{}, fmt.Errorf("venue ID is required")
	}

	if len(input.Items) == 0 {
		return CreateOrderResult{}, fmt.Errorf("order must contain at least one item")
	}

	if input.Type != domain.OrderTypeDineIn &&
		input.Type != domain.OrderTypePickup &&
		input.Type != domain.OrderTypeDelivery {
		return CreateOrderResult{}, fmt.Errorf("invalid order type")
	}

	if input.PaymentMethod != domain.PaymentMethodOnline &&
		input.PaymentMethod != domain.PaymentMethodCounter {
		return CreateOrderResult{}, fmt.Errorf("invalid payment method")
	}

	itemIDs := make([]string, 0, len(input.Items))
	seen := make(map[string]bool, len(input.Items))

	for _, item := range input.Items {
		if item.ItemID == "" {
			return CreateOrderResult{}, fmt.Errorf("item ID is required")
		}
		if item.Quantity <= 0 {
			return CreateOrderResult{}, fmt.Errorf("quantity must be greater than zero")
		}
		if seen[item.ItemID] {
			return CreateOrderResult{}, fmt.Errorf("duplicate item ID: %s", item.ItemID)
		}

		seen[item.ItemID] = true
		itemIDs = append(itemIDs, item.ItemID)
	}
	now := s.now()

	tehran, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("load Tehran timezone: %w", err)
	}

	businessDate := now.In(tehran)

	order := domain.Order{
		VenueID:    input.VenueID,
		BranchID:   input.BranchID,
		TableID:    input.TableID,
		TableLabel: input.TableLabel,
		BusinessDate: time.Date(
			businessDate.Year(),
			businessDate.Month(),
			businessDate.Day(),
			0, 0, 0, 0, tehran,
		),
		Type:          input.Type,
		PaymentMethod: input.PaymentMethod,
		PaymentStatus: domain.PaymentStatusUnpaid,
		Status:        domain.OrderStatusPending,
		Note:          input.Note,
		Locale:        input.Locale,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	idempotencyKey := strings.TrimSpace(input.IdempotencyKey)

	if idempotencyKey != "" {
		requestHash, err := hashCreateOrderRequest(input)
		if err != nil {
			return CreateOrderResult{}, fmt.Errorf("hash create order request: %w", err)
		}

		order.IdempotencyKey = idempotencyKey
		order.IdempotencyRequestHash = requestHash

		existing, found, err := s.repo.FindIdempotent(ctx, order)
		if err != nil {
			return CreateOrderResult{}, fmt.Errorf("find idempotent order: %w", err)
		}
		if found {
			return CreateOrderResult{Order: existing.Order}, nil
		}
	}

	catalogCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	catalogItems, err := s.catalog.GetItems(catalogCtx, input.VenueID, itemIDs)
	cancel()

	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("get catalog items: %w", err)
	}

	if input.PaymentMethod == domain.PaymentMethodOnline {
		order.Status = domain.OrderStatusAwaitingPayment
		expiresAt := now.Add(15 * time.Minute)
		order.ExpiresAt = &expiresAt
	}

	items := make([]domain.OrderItem, 0, len(input.Items))

	for _, requestedItem := range input.Items {
		catalogItem, exists := catalogItems[requestedItem.ItemID]
		if !exists {
			return CreateOrderResult{}, fmt.Errorf(
				"catalog item not found: %s",
				requestedItem.ItemID,
			)
		}

		if catalogItem.UnitPriceRial < 0 {
			return CreateOrderResult{}, fmt.Errorf("catalog returned a negative price")
		}

		if catalogItem.NameSnapshot["fa"] == "" {
			return CreateOrderResult{}, fmt.Errorf(
				"catalog item %s has no Persian name",
				requestedItem.ItemID,
			)
		}

		quantity := int64(requestedItem.Quantity)
		if catalogItem.UnitPriceRial > 0 &&
			quantity > int64(^uint64(0)>>1)/catalogItem.UnitPriceRial {
			return CreateOrderResult{}, fmt.Errorf("item total overflows int64")
		}

		lineTotal := catalogItem.UnitPriceRial * quantity

		item := domain.OrderItem{
			VenueID:       input.VenueID,
			ItemID:        catalogItem.ID,
			NameSnapshot:  catalogItem.NameSnapshot,
			UnitPriceRial: catalogItem.UnitPriceRial,
			Quantity:      requestedItem.Quantity,
			LineTotalRial: lineTotal,
			Note:          requestedItem.Note,
		}

		if err := item.Validate(); err != nil {
			return CreateOrderResult{}, fmt.Errorf("validate item %s: %w", item.ItemID, err)
		}

		if order.SubtotalRial > int64(^uint64(0)>>1)-lineTotal {
			return CreateOrderResult{}, fmt.Errorf("order total overflows int64")
		}

		order.SubtotalRial += lineTotal
		items = append(items, item)
	}

	order.TotalRial = order.SubtotalRial

	// Generate a 128-bit token. Only its SHA-256 hash is persisted.
	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return CreateOrderResult{}, fmt.Errorf("generate order token: %w", err)
	}
	orderToken := base64.RawURLEncoding.EncodeToString(tokenBytes)
	tokenHash := sha256.Sum256([]byte(orderToken))
	order.OrderTokenHash = hex.EncodeToString(tokenHash[:])

	created, err := s.repo.Create(ctx, order, items)
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("create order: %w", err)
	}

	result := CreateOrderResult{Order: created.Order}
	if created.Created {
		result.OrderToken = orderToken
	}
	return result, nil
}
