package service

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

func TestListCursorRoundTrip(t *testing.T) {
	t.Parallel()

	const id = "550e8400-e29b-41d4-a716-446655440000"
	tehran := time.FixedZone("Asia/Tehran", 3*3600+30*60)
	createdAt := time.Date(2027, 1, 1, 12, 34, 56, 123456000, tehran)

	encoded := encodeListCursor(listCursor{CreatedAt: createdAt, ID: id})
	decoded, err := decodeListCursor(encoded)
	if err != nil {
		t.Fatalf("decodeListCursor() error = %v", err)
	}

	if !decoded.CreatedAt.Equal(createdAt) {
		t.Errorf("created_at = %v, want %v", decoded.CreatedAt, createdAt)
	}
	if decoded.CreatedAt.Location() != time.UTC {
		t.Errorf("created_at location = %v, want UTC", decoded.CreatedAt.Location())
	}
	if decoded.ID != id {
		t.Errorf("ID = %q, want %q", decoded.ID, id)
	}
}

func TestDecodeListCursorRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	encode := func(payload string) string {
		return base64.RawURLEncoding.EncodeToString([]byte(payload))
	}

	tests := []struct {
		name string
		raw  string
	}{
		{name: "too long", raw: strings.Repeat("a", maxCursorLength+1)},
		{name: "not base64", raw: "%%%"},
		{name: "missing separator", raw: encode("2027-01-01T00:00:00Z")},
		{name: "empty id", raw: encode("2027-01-01T00:00:00Z|")},
		{name: "invalid timestamp", raw: encode("yesterday|550e8400-e29b-41d4-a716-446655440000")},
		{name: "invalid id", raw: encode("2027-01-01T00:00:00Z|not-a-uuid")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := decodeListCursor(tt.raw)
			if !errors.Is(err, model.ErrInvalidArgument) {
				t.Fatalf("error = %v, want ErrInvalidArgument", err)
			}
		})
	}
}
