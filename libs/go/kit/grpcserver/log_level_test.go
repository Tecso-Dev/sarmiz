package grpcserver

import (
	"log/slog"
	"testing"

	"google.golang.org/grpc/codes"
)

func TestLogLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code codes.Code
		want slog.Level
	}{
		{codes.OK, slog.LevelInfo},
		{codes.InvalidArgument, slog.LevelWarn},
		{codes.NotFound, slog.LevelWarn},
		{codes.Unauthenticated, slog.LevelWarn},
		{codes.Canceled, slog.LevelWarn},
		{codes.Internal, slog.LevelError},
		{codes.Unknown, slog.LevelError},
		{codes.Unavailable, slog.LevelError},
		{codes.DeadlineExceeded, slog.LevelError},
	}

	for _, tt := range tests {
		t.Run(tt.code.String(), func(t *testing.T) {
			t.Parallel()

			if got := logLevel(tt.code); got != tt.want {
				t.Errorf("logLevel(%s) = %s, want %s", tt.code, got, tt.want)
			}
		})
	}
}
