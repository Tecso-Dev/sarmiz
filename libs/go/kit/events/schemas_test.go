package events

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// schemaSubjects are the nine events of SPEC 6.3. Every subject must have a
// schema file named <subject>.schema.json in proto/events, and a published
// event must validate against its schema before it goes to the outbox tests.
var schemaSubjects = []string{
	"sarmiz.catalog.menu.changed",
	"sarmiz.catalog.venue.updated",
	"sarmiz.catalog.import.requested",
	"sarmiz.ai.import.completed",
	"sarmiz.order.order.created",
	"sarmiz.order.order.status_changed",
	"sarmiz.order.order.paid",
	"sarmiz.order.service_request.created",
	"sarmiz.order.service_request.resolved",
}

// schemaDir is proto/events relative to this package directory:
// events -> kit -> go -> libs -> repository root.
const schemaDir = "../../../../proto/events"

// testItemID is a second fixed UUID, for fields other than the venue id.
const testItemID = "22222222-2222-4222-8222-222222222222"

// compileEventSchemas compiles every schema file. Format assertions are on so
// the date-time format of time is checked, not just documented.
func compileEventSchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	schemas := make(map[string]*jsonschema.Schema, len(schemaSubjects))
	for _, subject := range schemaSubjects {
		path := filepath.Join(schemaDir, subject+".schema.json")
		sch, err := c.Compile(path)
		if err != nil {
			t.Fatalf("compile %s: %v", path, err)
		}
		schemas[subject] = sch
	}
	return schemas
}

// validSample returns sample data for one subject, matching the SPEC 6.3
// payload table. Money values are integer Rial.
func validSample(subject string) map[string]any {
	switch subject {
	case "sarmiz.catalog.menu.changed":
		return map[string]any{"venue_id": testVenueID, "menu_version": 7}
	case "sarmiz.catalog.venue.updated":
		return map[string]any{"venue_id": testVenueID}
	case "sarmiz.catalog.import.requested":
		return map[string]any{
			"job_id":      testItemID,
			"venue_id":    testVenueID,
			"kind":        "photo",
			"file_key":    "imports/menu-photo.jpg",
			"locale_hint": "fa",
		}
	case "sarmiz.ai.import.completed":
		return map[string]any{
			"job_id": testItemID,
			"status": "ready",
			"draft":  map[string]any{"menu_version": 8},
			"error":  nil,
		}
	case "sarmiz.order.order.created":
		return map[string]any{
			"order_id":      testItemID,
			"venue_id":      testVenueID,
			"code":          12,
			"table_label":   "T-4",
			"status":        "pending",
			"subtotal_rial": 2400000,
			"total_rial":    2400000,
			"lines": []any{map[string]any{
				"item_id":         testItemID,
				"name_snapshot":   map[string]any{"fa": "قهوه"},
				"quantity":        2,
				"unit_price_rial": 1200000,
				"line_total_rial": 2400000,
			}},
		}
	case "sarmiz.order.order.status_changed":
		return map[string]any{
			"order_id": testItemID,
			"venue_id": testVenueID,
			"from":     "pending",
			"to":       "accepted",
		}
	case "sarmiz.order.order.paid":
		return map[string]any{
			"order_id":    testItemID,
			"venue_id":    testVenueID,
			"amount_rial": 2400000,
			"method":      "counter",
		}
	case "sarmiz.order.service_request.created":
		return map[string]any{
			"request_id":  testItemID,
			"venue_id":    testVenueID,
			"table_label": "T-4",
			"type":        "waiter",
		}
	case "sarmiz.order.service_request.resolved":
		return map[string]any{"request_id": testItemID, "venue_id": testVenueID}
	default:
		panic("events: unknown subject " + subject)
	}
}

// sampleDocument builds a full envelope with events.New and decodes it the way
// a consumer receives it: marshal, then unmarshal into a generic map.
func sampleDocument(t *testing.T, subject string) map[string]any {
	t.Helper()
	env, err := New(subject, testVenueID, validSample(subject))
	if err != nil {
		t.Fatalf("new envelope %s: %v", subject, err)
	}
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal %s: %v", subject, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal %s: %v", subject, err)
	}
	return doc
}

type schemaMutation struct {
	name   string
	mutate func(doc map[string]any)
}

// envelopeMutations break the shared envelope; every schema must reject them.
var envelopeMutations = []schemaMutation{
	{"id is not a UUID", func(d map[string]any) { d["id"] = "not-a-uuid" }},
	{"type is not the subject", func(d map[string]any) { d["type"] = "sarmiz.example.nothing" }},
	{"version is not 1", func(d map[string]any) { d["version"] = 2 }},
	{"venue_id is missing", func(d map[string]any) { delete(d, "venue_id") }},
	{"data is missing", func(d map[string]any) { delete(d, "data") }},
	{"traceparent is malformed", func(d map[string]any) { d["traceparent"] = "00-zz" }},
	{"time is not UTC", func(d map[string]any) {
		d["time"] = "2026-12-28T10:00:00+03:30"
	}},
}

// dataMutations break one data field per subject; the schema of that subject
// must reject them.
var dataMutations = map[string][]schemaMutation{
	"sarmiz.catalog.menu.changed": {
		{"menu_version is negative", func(d map[string]any) {
			d["data"].(map[string]any)["menu_version"] = -1
		}},
		{"data venue_id is not a UUID", func(d map[string]any) {
			d["data"].(map[string]any)["venue_id"] = "nope"
		}},
	},
	"sarmiz.catalog.venue.updated": {
		{"data venue_id is not a UUID", func(d map[string]any) {
			d["data"].(map[string]any)["venue_id"] = "nope"
		}},
	},
	"sarmiz.catalog.import.requested": {
		{"kind is not photo or excel", func(d map[string]any) {
			d["data"].(map[string]any)["kind"] = "pdf"
		}},
	},
	"sarmiz.ai.import.completed": {
		{"status is not an ending state", func(d map[string]any) {
			d["data"].(map[string]any)["status"] = "queued"
		}},
	},
	"sarmiz.order.order.created": {
		{"lines is empty", func(d map[string]any) {
			d["data"].(map[string]any)["lines"] = []any{}
		}},
		{"quantity is zero", func(d map[string]any) {
			line := d["data"].(map[string]any)["lines"].([]any)[0].(map[string]any)
			line["quantity"] = 0
		}},
		{"total_rial is negative", func(d map[string]any) {
			d["data"].(map[string]any)["total_rial"] = -5
		}},
		{"status is unknown", func(d map[string]any) {
			d["data"].(map[string]any)["status"] = "flying"
		}},
		{"name_snapshot has no fa", func(d map[string]any) {
			line := d["data"].(map[string]any)["lines"].([]any)[0].(map[string]any)
			line["name_snapshot"] = map[string]any{"en": "Coffee"}
		}},
	},
	"sarmiz.order.order.status_changed": {
		{"to is not a known status", func(d map[string]any) {
			d["data"].(map[string]any)["to"] = "flying"
		}},
	},
	"sarmiz.order.order.paid": {
		{"amount_rial is negative", func(d map[string]any) {
			d["data"].(map[string]any)["amount_rial"] = -1
		}},
		{"method is unknown", func(d map[string]any) {
			d["data"].(map[string]any)["method"] = "cash"
		}},
	},
	"sarmiz.order.service_request.created": {
		{"type is not waiter or bill", func(d map[string]any) {
			d["data"].(map[string]any)["type"] = "magic"
		}},
	},
	"sarmiz.order.service_request.resolved": {
		{"request_id is missing", func(d map[string]any) {
			delete(d["data"].(map[string]any), "request_id")
		}},
	},
}

// TestSchemaFiles checks proto/events holds exactly one schema per SPEC 6.3
// subject: nothing missing, nothing extra.
func TestSchemaFiles(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(schemaDir)
	if err != nil {
		t.Fatalf("read %s: %v", schemaDir, err)
	}
	got := make(map[string]bool)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".schema.json") {
			got[e.Name()] = true
		}
	}
	for _, subject := range schemaSubjects {
		name := subject + ".schema.json"
		if !got[name] {
			t.Errorf("missing schema file %s", name)
		}
		delete(got, name)
	}
	for name := range got {
		t.Errorf("unexpected schema file %s", name)
	}
}

// TestSchemaSamplesValidate checks that a valid envelope built with events.New
// passes its own schema, for all nine subjects.
func TestSchemaSamplesValidate(t *testing.T) {
	t.Parallel()
	schemas := compileEventSchemas(t)
	for _, subject := range schemaSubjects {
		subject := subject
		t.Run(subject, func(t *testing.T) {
			t.Parallel()
			doc := sampleDocument(t, subject)
			if err := schemas[subject].Validate(doc); err != nil {
				t.Errorf("valid sample rejected: %v", err)
			}
		})
	}
}

// TestSchemaSamplesReject checks that broken envelopes and broken payloads are
// rejected: a bad UUID, a wrong subject, a missing field, a negative amount.
func TestSchemaSamplesReject(t *testing.T) {
	t.Parallel()
	schemas := compileEventSchemas(t)
	for _, subject := range schemaSubjects {
		subject := subject
		mutations := append([]schemaMutation{}, envelopeMutations...)
		mutations = append(mutations, dataMutations[subject]...)
		for _, m := range mutations {
			m := m
			t.Run(subject+"/"+m.name, func(t *testing.T) {
				t.Parallel()
				doc := sampleDocument(t, subject)
				m.mutate(doc)
				if err := schemas[subject].Validate(doc); err == nil {
					t.Errorf("mutation %q was accepted", m.name)
				}
			})
		}
	}
}
