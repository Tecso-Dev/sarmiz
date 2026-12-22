package grpcserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const requestIDHeader = "x-request-id"

type requestIDContextKey struct{}

// RequestID returns the request ID stored in ctx, or an empty string.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDContextKey{}).(string)
	return id
}

// RequestIDUnaryInterceptor reads a valid incoming request ID or generates one.
func RequestIDUnaryInterceptor() grpc.UnaryServerInterceptor {
	return requestIDUnaryInterceptor(newRequestID)
}

func requestIDUnaryInterceptor(generate func() (string, error)) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx, err := withRequestID(ctx, generate)
		if err != nil {
			return nil, status.Error(codes.Internal, "internal error")
		}

		// Echo the id so a caller that sent none can find its request in the logs.
		// SetHeader only fails outside a real RPC, and the call must not fail for it.
		_ = grpc.SetHeader(ctx, metadata.Pairs(requestIDHeader, RequestID(ctx)))

		ctx = extractTraceContext(ctx)
		return handler(ctx, req)
	}
}

// RequestIDStreamInterceptor adds request ID and trace context to stream contexts.
func RequestIDStreamInterceptor() grpc.StreamServerInterceptor {
	return requestIDStreamInterceptor(newRequestID)
}

func requestIDStreamInterceptor(generate func() (string, error)) grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx, err := withRequestID(stream.Context(), generate)
		if err != nil {
			return status.Error(codes.Internal, "internal error")
		}

		_ = stream.SetHeader(metadata.Pairs(requestIDHeader, RequestID(ctx)))

		ctx = extractTraceContext(ctx)
		return handler(srv, &contextServerStream{
			ServerStream: stream,
			ctx:          ctx,
		})
	}
}

func withRequestID(
	ctx context.Context,
	generate func() (string, error),
) (context.Context, error) {
	if id := incomingRequestID(ctx); id != "" {
		return context.WithValue(ctx, requestIDContextKey{}, id), nil
	}

	id, err := generate()
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, requestIDContextKey{}, id), nil
}

func incomingRequestID(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}

	values := md.Get(requestIDHeader)
	if len(values) != 1 {
		return ""
	}

	id := strings.TrimSpace(values[0])
	if !validRequestID(id) {
		return ""
	}

	return id
}

func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}

	for _, r := range id {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '-' || r == '_' || r == '.' {
			continue
		}
		return false
	}

	return true
}

func newRequestID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw[:]), nil
}

func extractTraceContext(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}

	values := md.Get("traceparent")
	if len(values) != 1 {
		return ctx
	}

	carrier := propagation.MapCarrier{
		"traceparent": values[0],
	}
	return propagation.TraceContext{}.Extract(ctx, carrier)
}

// trustedIDs returns the user and venue ids the gateway puts in trusted
// metadata (SPEC 6.2: x-user-id, x-venue-id). Either may be empty; guests
// have no user id. The values are only as trustworthy as the metadata, which
// only the gateway can set.
func trustedIDs(ctx context.Context) (userID, venueID string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", ""
	}

	if values := md.Get("x-user-id"); len(values) == 1 {
		userID = strings.TrimSpace(values[0])
	}
	if values := md.Get("x-venue-id"); len(values) == 1 {
		venueID = strings.TrimSpace(values[0])
	}
	return userID, venueID
}

type contextServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *contextServerStream) Context() context.Context {
	return s.ctx
}
