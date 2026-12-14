package grpcserver

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestRecoveryUnaryInterceptorRecoversPanic(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	interceptor := RecoveryUnaryInterceptor(logger)

	const secret = "sensitive panic details"
	ctx, ctxErr := withRequestID(
		metadata.NewIncomingContext(
			context.Background(),
			metadata.Pairs("x-request-id", "req-123"),
		),
		newRequestID,
	)
	if ctxErr != nil {
		t.Fatalf("withRequestID() error: %v", ctxErr)
	}

	_, err := interceptor(
		ctx,
		nil,
		&grpc.UnaryServerInfo{FullMethod: "/test.Service/Call"},
		func(context.Context, any) (any, error) {
			panic(secret)
		},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("status.Code(err) = %v, want %v", status.Code(err), codes.Internal)
	}
	if got := status.Convert(err).Message(); got != "internal error" {
		t.Fatalf("error message = %q, want %q", got, "internal error")
	}
	if strings.Contains(status.Convert(err).Message(), secret) {
		t.Fatal("panic details leaked to client")
	}

	logOutput := output.String()
	if strings.Contains(logOutput, secret) {
		t.Fatal("panic details leaked to logs")
	}
	if !strings.Contains(logOutput, "req-123") {
		t.Fatal("expected request ID in server log")
	}

	var fields map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &fields); err != nil {
		t.Fatalf("log output is not valid JSON: %v", err)
	}
	if fields["grpc_method"] != "/test.Service/Call" {
		t.Fatalf("unexpected grpc_method: %v", fields["grpc_method"])
	}
}

func TestRecoveryUnaryInterceptorPreservesNormalResult(t *testing.T) {
	t.Parallel()

	interceptor := RecoveryUnaryInterceptor(nil)
	want := "ok"

	got, err := interceptor(
		context.Background(),
		nil,
		&grpc.UnaryServerInfo{FullMethod: "/test.Service/Call"},
		func(context.Context, any) (any, error) {
			return want, nil
		},
	)
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
	if got != want {
		t.Fatalf("response = %v, want %q", got, want)
	}
}

func TestRecoveryStreamInterceptorRecoversPanic(t *testing.T) {
	t.Parallel()

	interceptor := RecoveryStreamInterceptor(nil)
	stream := &testServerStream{ctx: context.Background()}

	err := interceptor(
		nil,
		stream,
		&grpc.StreamServerInfo{FullMethod: "/test.Service/Stream"},
		func(any, grpc.ServerStream) error {
			panic("sensitive stream panic")
		},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("status.Code(err) = %v, want %v", status.Code(err), codes.Internal)
	}
	if got := status.Convert(err).Message(); got != "internal error" {
		t.Fatalf("error message = %q, want %q", got, "internal error")
	}
}

func TestRecoveryStreamInterceptorPreservesNormalResult(t *testing.T) {
	t.Parallel()

	interceptor := RecoveryStreamInterceptor(nil)
	stream := &testServerStream{ctx: context.Background()}

	err := interceptor(
		nil,
		stream,
		&grpc.StreamServerInfo{FullMethod: "/test.Service/Stream"},
		func(any, grpc.ServerStream) error {
			return nil
		},
	)
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}
