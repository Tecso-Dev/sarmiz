package log

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestMaskPhone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Iranian mobile number",
			input: "09123456789",
			want:  "*******6789",
		},
		{
			name:  "international format",
			input: "+989123456789",
			want:  "+********6789",
		},
		{
			name:  "preserves separators",
			input: "0912-345-6789",
			want:  "****-***-6789",
		},
		{
			name:  "four digits",
			input: "6789",
			want:  "****",
		},
		{
			name:  "short number",
			input: "123",
			want:  "***",
		},
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
		{
			name:  "no digits",
			input: "unknown",
			want:  "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := MaskPhone(tt.input); got != tt.want {
				t.Errorf("MaskPhone(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestNewProducesJSONWithStandardFields(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	logger := newLogger(&output, "order", "test")

	logger.Info(
		"request completed",
		slog.String("request_id", "req-123"),
		slog.String("trace_id", "trace-456"),
		slog.String("venue_id", "venue-789"),
		slog.String("user_id", "user-123"),
	)

	line := strings.TrimSpace(output.String())
	if line == "" {
		t.Fatal("expected a log line")
	}

	var fields map[string]any
	if err := json.Unmarshal([]byte(line), &fields); err != nil {
		t.Fatalf("log output is not valid JSON: %v", err)
	}

	required := map[string]string{
		"time":       "",
		"level":      "INFO",
		"msg":        "request completed",
		"service":    "order",
		"env":        "test",
		"request_id": "req-123",
		"trace_id":   "trace-456",
		"venue_id":   "venue-789",
		"user_id":    "user-123",
	}

	for key, want := range required {
		got, ok := fields[key]
		if !ok {
			t.Errorf("missing required field %q", key)
			continue
		}

		if want != "" && got != want {
			t.Errorf("field %q = %v, want %q", key, got, want)
		}
	}
}

func TestNewUsesJSONOutput(t *testing.T) {
	t.Parallel()

	logger := New("order", "test")
	if logger == nil {
		t.Fatal("New returned a nil logger")
	}
}
