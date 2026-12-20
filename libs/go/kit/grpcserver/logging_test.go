package grpcserver

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func newTestLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buf, nil))
}

func TestLoggingUnaryInterceptorLogsCompletion(t *testing.T) {
	t.Parallel()

	const traceparent = "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"x-request-id", "req-log-1",
		"traceparent", traceparent,
	))

	var buf bytes.Buffer
	logger := newTestLogger(&buf)

	info := &grpc.UnaryServerInfo{FullMethod: "/test.Log/Call"}
	handler := func(context.Context, any) (any, error) { return nil, nil }

	_, err := RequestIDUnaryInterceptor()(ctx, nil, info, func(ctx context.Context, req any) (any, error) {
		return LoggingUnaryInterceptor(logger)(ctx, req, info, handler)
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}

	entry := decodeLogEntry(t, &buf)
	if entry["grpc_method"] != "/test.Log/Call" {
		t.Fatalf("grpc_method = %v, want /test.Log/Call", entry["grpc_method"])
	}
	if entry["grpc_code"] != "OK" {
		t.Fatalf("grpc_code = %v, want OK", entry["grpc_code"])
	}
	if entry["request_id"] != "req-log-1" {
		t.Fatalf("request_id = %v, want req-log-1", entry["request_id"])
	}
	if entry["trace_id"] != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("trace_id = %v", entry["trace_id"])
	}
	if entry["event"] != "grpc_request" {
		t.Fatalf("event = %v, want grpc_request", entry["event"])
	}
	if _, ok := entry["duration_ms"]; !ok {
		t.Fatal("duration_ms missing from log entry")
	}
}

func TestLoggingUnaryInterceptorLogsErrorCode(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := newTestLogger(&buf)

	_, err := LoggingUnaryInterceptor(logger)(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Log/Failure",
	}, func(context.Context, any) (any, error) {
		return nil, status.Error(codes.Internal, "boom")
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("status.Code(err) = %v, want %v", status.Code(err), codes.Internal)
	}

	entry := decodeLogEntry(t, &buf)
	if entry["grpc_code"] != "Internal" {
		t.Fatalf("grpc_code = %v, want Internal", entry["grpc_code"])
	}
	if _, ok := entry["request_id"]; ok {
		t.Fatal("request_id must be absent when there is none")
	}
	if _, ok := entry["user_id"]; ok {
		t.Fatal("user_id must be absent when there is none")
	}
	if _, ok := entry["venue_id"]; ok {
		t.Fatal("venue_id must be absent when there is none")
	}
}

func TestLoggingUnaryInterceptorLogsTrustedIDs(t *testing.T) {
	t.Parallel()

	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"x-user-id", "user-1",
		"x-venue-id", "venue-1",
	))

	var buf bytes.Buffer
	logger := newTestLogger(&buf)

	_, err := LoggingUnaryInterceptor(logger)(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Log/Call",
	}, func(context.Context, any) (any, error) { return nil, nil })
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}

	entry := decodeLogEntry(t, &buf)
	if entry["user_id"] != "user-1" {
		t.Fatalf("user_id = %v, want user-1", entry["user_id"])
	}
	if entry["venue_id"] != "venue-1" {
		t.Fatalf("venue_id = %v, want venue-1", entry["venue_id"])
	}
}

func TestLoggingStreamInterceptorLogsCompletion(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := newTestLogger(&buf)

	stream := &testServerStream{ctx: context.Background()}
	err := LoggingStreamInterceptor(logger)(nil, stream, &grpc.StreamServerInfo{
		FullMethod: "/test.Log/Stream",
	}, func(any, grpc.ServerStream) error {
		return nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}

	entry := decodeLogEntry(t, &buf)
	if entry["grpc_method"] != "/test.Log/Stream" {
		t.Fatalf("grpc_method = %v, want /test.Log/Stream", entry["grpc_method"])
	}
}

func decodeLogEntry(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("decode log entry: %v (raw: %s)", err, buf.String())
	}
	return entry
}
