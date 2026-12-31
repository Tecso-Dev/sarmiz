// Package events holds what every Sarmiz service needs to publish and consume
// events the same way (SPEC 6.3): the envelope, the transactional outbox, the
// relay and the idempotent consumer.
package events

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

// Version is the envelope version of every event published today. An
// incompatible change to an event's data needs a new version.
const Version = 1

var (
	// subjectPattern is sarmiz.<service>.<entity>.<event>.
	subjectPattern = regexp.MustCompile(`^sarmiz\.[a-z_]+\.[a-z_]+\.[a-z_]+$`)
	uuidPattern    = regexp.MustCompile(
		`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// Envelope is the shape of every event (SPEC 6.3). Type is also the subject.
type Envelope struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	Version     int             `json:"version"`
	Time        time.Time       `json:"time"`
	VenueID     string          `json:"venue_id"`
	Traceparent string          `json:"traceparent,omitempty"`
	Data        json.RawMessage `json:"data"`
}

// New builds an envelope with a fresh id and the current time. data must
// marshal to a JSON object. Errors never include the data itself.
func New(eventType, venueID string, data any) (Envelope, error) {
	if !subjectPattern.MatchString(eventType) {
		return Envelope{}, fmt.Errorf("events: type %q is not sarmiz.<service>.<entity>.<event>", eventType)
	}
	if !uuidPattern.MatchString(venueID) {
		return Envelope{}, fmt.Errorf("events: %s: venue_id is not a UUID", eventType)
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return Envelope{}, fmt.Errorf("events: %s: marshal data: %w", eventType, err)
	}
	if !bytes.HasPrefix(raw, []byte("{")) {
		return Envelope{}, fmt.Errorf("events: %s: data must be a JSON object", eventType)
	}

	id, err := newUUID()
	if err != nil {
		return Envelope{}, fmt.Errorf("events: %s: new id: %w", eventType, err)
	}

	return Envelope{
		ID:      id,
		Type:    eventType,
		Version: Version,
		Time:    time.Now().UTC(),
		VenueID: venueID,
		Data:    raw,
	}, nil
}

// validateEnvelope checks the fields every stored event must carry: the type,
// the id and the venue. New builds envelopes that already satisfy it;
// AddToOutbox runs it too, so a hand-built envelope cannot reach the database
// with a bad type, id or venue. Errors never include the data itself.
func validateEnvelope(e Envelope) error {
	if !subjectPattern.MatchString(e.Type) {
		return fmt.Errorf("events: type %q is not sarmiz.<service>.<entity>.<event>", e.Type)
	}
	if !uuidPattern.MatchString(e.ID) {
		return fmt.Errorf("events: %s: id is not a UUID", e.Type)
	}
	if !uuidPattern.MatchString(e.VenueID) {
		return fmt.Errorf("events: %s: venue_id is not a UUID", e.Type)
	}
	return nil
}

// newUUID returns a random (version 4) UUID.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
