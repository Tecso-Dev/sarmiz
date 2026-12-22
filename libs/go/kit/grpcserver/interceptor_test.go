package grpcserver

import (
	"context"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestRequestIDUnaryInterceptorPreservesValidID(t *testing.T) {
	t.Parallel()

	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("x-request-id", "req-123"),
	)

	interceptor := RequestIDUnaryInterceptor()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Call",
	}, func(ctx context.Context, _ any) (any, error) {
		if got := RequestID(ctx); got != "req-123" {
			t.Fatalf("RequestID() = %q, want %q", got, "req-123")
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestRequestIDUnaryInterceptorGeneratesMissingID(t *testing.T) {
	t.Parallel()

	interceptor := RequestIDUnaryInterceptor()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Call",
	}, func(ctx context.Context, _ any) (any, error) {
		id := RequestID(ctx)
		if len(id) != 32 {
			t.Fatalf("generated request ID length = %d, want 32", len(id))
		}
		if !validRequestID(id) {
			t.Fatalf("generated invalid request ID %q", id)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestRequestIDUnaryInterceptorReplacesInvalidID(t *testing.T) {
	t.Parallel()

	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("x-request-id", "bad id"),
	)

	interceptor := RequestIDUnaryInterceptor()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Call",
	}, func(ctx context.Context, _ any) (any, error) {
		id := RequestID(ctx)
		if id == "" || id == "bad id" {
			t.Fatalf("unexpected request ID %q", id)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestRequestIDUnaryInterceptorExtractsTraceContext(t *testing.T) {
	t.Parallel()

	const traceparent = "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"
	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("traceparent", traceparent),
	)

	interceptor := RequestIDUnaryInterceptor()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Call",
	}, func(ctx context.Context, _ any) (any, error) {
		sc := trace.SpanContextFromContext(ctx)
		if !sc.IsValid() {
			t.Fatal("expected a valid span context")
		}
		if got := sc.TraceID().String(); got != "0123456789abcdef0123456789abcdef" {
			t.Fatalf("trace ID = %q", got)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestValidRequestID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "letters and digits", id: "req-123_abc.X", want: true},
		{name: "empty", id: "", want: false},
		{name: "spaces", id: "req 123", want: false},
		{name: "newline", id: "req\n123", want: false},
		{name: "too long", id: string(make([]byte, 129)), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validRequestID(tt.id); got != tt.want {
				t.Fatalf("validRequestID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

type testServerStream struct {
	grpc.ServerStream
	ctx    context.Context
	header metadata.MD
}

func (s *testServerStream) SetHeader(md metadata.MD) error {
	s.header = metadata.Join(s.header, md)
	return nil
}

func (s *testServerStream) Context() context.Context {
	return s.ctx
}

func TestRequestIDStreamInterceptorPreservesValidID(t *testing.T) {
	t.Parallel()

	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("x-request-id", "stream-123"),
	)
	stream := &testServerStream{ctx: ctx}
	interceptor := RequestIDStreamInterceptor()

	err := interceptor(nil, stream, &grpc.StreamServerInfo{
		FullMethod: "/test.Service/Stream",
	}, func(_ any, got grpc.ServerStream) error {
		if id := RequestID(got.Context()); id != "stream-123" {
			t.Fatalf("RequestID() = %q, want %q", id, "stream-123")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
	if got := stream.header.Get(requestIDHeader); len(got) != 1 || got[0] != "stream-123" {
		t.Errorf("echoed request id = %v, want [stream-123]", got)
	}
}

func TestRequestIDStreamInterceptorGeneratesMissingID(t *testing.T) {
	t.Parallel()

	stream := &testServerStream{ctx: context.Background()}
	interceptor := RequestIDStreamInterceptor()

	err := interceptor(nil, stream, &grpc.StreamServerInfo{
		FullMethod: "/test.Service/Stream",
	}, func(_ any, got grpc.ServerStream) error {
		id := RequestID(got.Context())
		if len(id) != 32 {
			t.Fatalf("generated request ID length = %d, want 32", len(id))
		}
		if !validRequestID(id) {
			t.Fatalf("generated invalid request ID %q", id)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestRequestIDStreamInterceptorExtractsTraceContext(t *testing.T) {
	t.Parallel()

	const traceparent = "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"
	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("traceparent", traceparent),
	)
	stream := &testServerStream{ctx: ctx}
	interceptor := RequestIDStreamInterceptor()

	err := interceptor(nil, stream, &grpc.StreamServerInfo{
		FullMethod: "/test.Service/Stream",
	}, func(_ any, got grpc.ServerStream) error {
		sc := trace.SpanContextFromContext(got.Context())
		if !sc.IsValid() {
			t.Fatal("expected a valid span context")
		}
		if got := sc.TraceID().String(); got != "0123456789abcdef0123456789abcdef" {
			t.Fatalf("trace ID = %q", got)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestRequestIDUnaryInterceptorReturnsInternalOnGenerationFailure(t *testing.T) {
	t.Parallel()

	interceptor := requestIDUnaryInterceptor(func() (string, error) {
		return "", errors.New("entropy unavailable")
	})

	handlerCalled := false
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Call",
	}, func(context.Context, any) (any, error) {
		handlerCalled = true
		return nil, nil
	})

	if handlerCalled {
		t.Fatal("handler must not run when request ID generation fails")
	}
	if status.Code(err) != codes.Internal {
		t.Fatalf("status.Code(err) = %v, want %v", status.Code(err), codes.Internal)
	}
	if got := status.Convert(err).Message(); got != "internal error" {
		t.Fatalf("error message = %q, want %q", got, "internal error")
	}
}

func TestRequestIDStreamInterceptorReturnsInternalOnGenerationFailure(t *testing.T) {
	t.Parallel()

	stream := &testServerStream{ctx: context.Background()}
	interceptor := requestIDStreamInterceptor(func() (string, error) {
		return "", errors.New("entropy unavailable")
	})

	handlerCalled := false
	err := interceptor(nil, stream, &grpc.StreamServerInfo{
		FullMethod: "/test.Service/Stream",
	}, func(any, grpc.ServerStream) error {
		handlerCalled = true
		return nil
	})

	if handlerCalled {
		t.Fatal("handler must not run when request ID generation fails")
	}
	if status.Code(err) != codes.Internal {
		t.Fatalf("status.Code(err) = %v, want %v", status.Code(err), codes.Internal)
	}
	if got := status.Convert(err).Message(); got != "internal error" {
		t.Fatalf("error message = %q, want %q", got, "internal error")
	}
}
