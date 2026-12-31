package events

import (
	"encoding/json"
	"testing"
	"time"
)

const testVenueID = "11111111-1111-4111-8111-111111111111"

func TestNew(t *testing.T) {
	t.Parallel()

	object := map[string]string{"order_id": "o-1"}

	tests := []struct {
		name      string
		eventType string
		venueID   string
		data      any
		wantErr   bool
	}{
		{"valid", "sarmiz.order.order.created", testVenueID, object, false},
		{"underscore entity", "sarmiz.order.service_request.created", testVenueID, object, false},
		{"missing part", "sarmiz.order.created", testVenueID, object, true},
		{"wrong prefix", "other.order.order.created", testVenueID, object, true},
		{"wildcard", "sarmiz.order.order.*", testVenueID, object, true},
		{"bad venue id", "sarmiz.order.order.created", "venue-1", object, true},
		{"data is not an object", "sarmiz.order.order.created", testVenueID, []int{1}, true},
		{"data is nil", "sarmiz.order.order.created", testVenueID, nil, true},
		{"data cannot be marshalled", "sarmiz.order.order.created", testVenueID, make(chan int), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := New(tt.eventType, tt.venueID, tt.data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !uuidPattern.MatchString(got.ID) || got.ID[14] != '4' {
				t.Errorf("ID = %q, want a version 4 UUID", got.ID)
			}
			if got.Version != Version || got.Type != tt.eventType || got.VenueID != tt.venueID {
				t.Errorf("envelope = %+v", got)
			}
			if got.Time.IsZero() || got.Time.Location() != time.UTC {
				t.Errorf("Time = %v, want a UTC time", got.Time)
			}
		})
	}
}

func TestValidateEnvelope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		event   Envelope
		wantErr bool
	}{
		{"valid", Envelope{ID: testVenueID, Type: "sarmiz.order.order.created", VenueID: testVenueID}, false},
		{"underscore entity", Envelope{ID: testVenueID, Type: "sarmiz.order.service_request.created", VenueID: testVenueID}, false},
		{"bad type", Envelope{ID: testVenueID, Type: "order.created", VenueID: testVenueID}, true},
		{"wrong prefix", Envelope{ID: testVenueID, Type: "other.order.order.created", VenueID: testVenueID}, true},
		{"empty id", Envelope{ID: "", Type: "sarmiz.order.order.created", VenueID: testVenueID}, true},
		{"id is not a uuid", Envelope{ID: "not-a-uuid", Type: "sarmiz.order.order.created", VenueID: testVenueID}, true},
		{"empty venue", Envelope{ID: testVenueID, Type: "sarmiz.order.order.created", VenueID: ""}, true},
		{"venue is not a uuid", Envelope{ID: testVenueID, Type: "sarmiz.order.order.created", VenueID: "venue-1"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateEnvelope(tt.event)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateEnvelope() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnvelopeJSONFieldNames(t *testing.T) {
	t.Parallel()

	event, err := New("sarmiz.order.order.created", testVenueID, map[string]int{"total_rial": 10})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	event.Traceparent = "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"

	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	want := []string{"id", "type", "version", "time", "venue_id", "traceparent", "data"}
	if len(fields) != len(want) {
		t.Errorf("fields = %v, want %v", fields, want)
	}
	for _, name := range want {
		if _, ok := fields[name]; !ok {
			t.Errorf("field %q is missing", name)
		}
	}
}
