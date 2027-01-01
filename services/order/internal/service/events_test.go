package service

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

const eventSchemaDir = "../../../../proto/events"

func compileOrderEventSchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()

	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	schemas := make(map[string]*jsonschema.Schema, 2)
	for _, subject := range []string{orderCreatedEventType, orderStatusChangedEventType} {
		path := filepath.Join(eventSchemaDir, subject+".schema.json")
		schema, err := compiler.Compile(path)
		if err != nil {
			t.Fatalf("compile %s: %v", path, err)
		}
		schemas[subject] = schema
	}
	return schemas
}

func eventDocument(t *testing.T, event events.Envelope) map[string]any {
	t.Helper()

	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	return document
}

func TestOrderStatusChangedEventMatchesSchema(t *testing.T) {
	t.Parallel()

	schemas := compileOrderEventSchemas(t)
	order := model.Order{ID: testOrderID, VenueID: testVenueID}

	event, err := orderStatusChangedEvent(order, model.OrderStatusPending, model.OrderStatusAccepted)
	if err != nil {
		t.Fatalf("orderStatusChangedEvent: %v", err)
	}
	if event.Type != orderStatusChangedEventType {
		t.Fatalf("type = %q, want %q", event.Type, orderStatusChangedEventType)
	}
	if err := schemas[orderStatusChangedEventType].Validate(eventDocument(t, event)); err != nil {
		t.Fatalf("event rejected by schema: %v", err)
	}

	var data orderStatusChangedData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	want := orderStatusChangedData{
		OrderID: testOrderID,
		VenueID: testVenueID,
		From:    model.OrderStatusPending,
		To:      model.OrderStatusAccepted,
	}
	if data != want {
		t.Fatalf("data = %+v, want %+v", data, want)
	}
}

func TestOrderCreatedEventMatchesSchema(t *testing.T) {
	t.Parallel()

	schemas := compileOrderEventSchemas(t)
	order := model.Order{
		ID:           testOrderID,
		VenueID:      testVenueID,
		Code:         12,
		TableLabel:   "T-4",
		Status:       model.OrderStatusPending,
		SubtotalRial: 2400000,
		TotalRial:    2400000,
		Items: []model.OrderItem{{
			ItemID:        "22222222-2222-4222-8222-222222222222",
			NameSnapshot:  map[string]string{"fa": "قهوه"},
			Quantity:      2,
			UnitPriceRial: 1200000,
			LineTotalRial: 2400000,
			OptionsSnapshot: []model.OrderItemOption{{
				OptionID:       "77777777-7777-4777-8777-777777777777",
				NameSnapshot:   map[string]string{"fa": "شیر"},
				PriceDeltaRial: 50000,
			}},
		}},
	}

	event, err := orderCreatedEvent(order)
	if err != nil {
		t.Fatalf("orderCreatedEvent: %v", err)
	}
	if event.Type != orderCreatedEventType {
		t.Fatalf("type = %q, want %q", event.Type, orderCreatedEventType)
	}
	if err := schemas[orderCreatedEventType].Validate(eventDocument(t, event)); err != nil {
		t.Fatalf("event rejected by schema: %v", err)
	}

	var data orderCreatedData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if data.OrderID != order.ID || data.VenueID != order.VenueID || data.Code != order.Code ||
		data.TableLabel != order.TableLabel || data.Status != order.Status ||
		data.SubtotalRial != order.SubtotalRial || data.TotalRial != order.TotalRial {
		t.Fatalf("data = %+v, want summary of %+v", data, order)
	}
	if len(data.Lines) != 1 {
		t.Fatalf("lines = %d, want 1", len(data.Lines))
	}
	line := data.Lines[0]
	if line.ItemID != order.Items[0].ItemID || line.Quantity != order.Items[0].Quantity ||
		line.UnitPriceRial != order.Items[0].UnitPriceRial ||
		line.LineTotalRial != order.Items[0].LineTotalRial ||
		line.NameSnapshot["fa"] != "قهوه" {
		t.Fatalf("line = %+v, want snapshot of %+v", line, order.Items[0])
	}
}

func TestOrderEventRejectsInvalidVenue(t *testing.T) {
	t.Parallel()

	order := model.Order{ID: testOrderID, VenueID: "not-a-uuid"}
	if _, err := orderStatusChangedEvent(order, model.OrderStatusPending, model.OrderStatusAccepted); err == nil {
		t.Fatal("orderStatusChangedEvent error = nil, want invalid venue error")
	}
	if _, err := orderCreatedEvent(order); err == nil {
		t.Fatal("orderCreatedEvent error = nil, want invalid venue error")
	}
}
