package service

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

const maxCursorLength = 256

var uuidPattern = regexp.MustCompile(
	`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
)

type listCursor struct {
	CreatedAt time.Time
	ID        string
}

// encodeListCursor builds the opaque cursor from the last returned row's
// (created_at, id), as described in guide 08. The encoding is an
// implementation detail; clients only pass it back unchanged.
func encodeListCursor(cursor listCursor) string {
	payload := cursor.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + cursor.ID
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeListCursor(raw string) (listCursor, error) {
	if len(raw) > maxCursorLength {
		return listCursor{}, fmt.Errorf("%w: cursor is too long", model.ErrInvalidArgument)
	}

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return listCursor{}, fmt.Errorf("%w: cursor is not valid base64", model.ErrInvalidArgument)
	}

	payload := string(decoded)
	separator := strings.LastIndex(payload, "|")
	if separator <= 0 || separator == len(payload)-1 {
		return listCursor{}, fmt.Errorf("%w: cursor has an unexpected format", model.ErrInvalidArgument)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, payload[:separator])
	if err != nil {
		return listCursor{}, fmt.Errorf("%w: cursor has an invalid timestamp", model.ErrInvalidArgument)
	}

	id := payload[separator+1:]
	if !uuidPattern.MatchString(id) {
		return listCursor{}, fmt.Errorf("%w: cursor has an invalid order id", model.ErrInvalidArgument)
	}

	return listCursor{CreatedAt: createdAt.UTC(), ID: strings.ToLower(id)}, nil
}
