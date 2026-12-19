package log

import (
	"io"
	"log/slog"
	"os"
	"unicode"
)

// New creates a JSON logger with the service and environment fields.
func New(service, env string) *slog.Logger {
	return newLogger(os.Stdout, service, env)
}

// MaskPhone hides all phone digits except the last four.
func MaskPhone(phone string) string {
	runes := []rune(phone)
	digitIndexes := make([]int, 0, len(runes))

	for i, r := range runes {
		if unicode.IsDigit(r) {
			digitIndexes = append(digitIndexes, i)
		}
	}

	if len(digitIndexes) == 0 {
		return phone
	}

	visibleDigits := 4
	if len(digitIndexes) <= visibleDigits {
		visibleDigits = 0
	}

	maskUntil := len(digitIndexes) - visibleDigits
	for _, index := range digitIndexes[:maskUntil] {
		runes[index] = '*'
	}

	return string(runes)
}

func newLogger(w io.Writer, service, env string) *slog.Logger {
	handler := slog.NewJSONHandler(w, nil)

	return slog.New(handler).With(
		slog.String("service", service),
		slog.String("env", env),
	)
}
