package grpcserver

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoggingUnaryInterceptor logs one line per completed unary RPC.
func LoggingUnaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logRPC(logger, ctx, info.FullMethod, err, time.Since(start))
		return resp, err
	}
}

// LoggingStreamInterceptor logs one line per completed streaming RPC.
func LoggingStreamInterceptor(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()
		err := handler(srv, stream)
		logRPC(logger, stream.Context(), info.FullMethod, err, time.Since(start))
		return err
	}
}

func logRPC(
	logger *slog.Logger,
	ctx context.Context,
	method string,
	err error,
	duration time.Duration,
) {
	if logger == nil {
		return
	}

	code := status.Code(err)

	attrs := []any{
		slog.String("event", "grpc_request"),
		slog.String("grpc_method", method),
		slog.String("grpc_code", code.String()),
		slog.Int64("duration_ms", duration.Milliseconds()),
	}

	if requestID := RequestID(ctx); requestID != "" {
		attrs = append(attrs, slog.String("request_id", requestID))
	}

	userID, venueID := trustedIDs(ctx)
	if userID != "" {
		attrs = append(attrs, slog.String("user_id", userID))
	}
	if venueID != "" {
		attrs = append(attrs, slog.String("venue_id", venueID))
	}

	if spanContext := trace.SpanContextFromContext(ctx); spanContext.IsValid() {
		attrs = append(attrs, slog.String("trace_id", spanContext.TraceID().String()))
	}

	logger.Log(ctx, logLevel(code), "gRPC request completed", attrs...)
}

// logLevel makes failed RPCs filterable: Error when the server is at fault,
// Warn for every other failure (the caller's input, identity or state).
func logLevel(code codes.Code) slog.Level {
	switch code {
	case codes.OK:
		return slog.LevelInfo
	case codes.Unknown, codes.DeadlineExceeded, codes.Unimplemented,
		codes.Internal, codes.Unavailable, codes.DataLoss:
		return slog.LevelError
	default:
		return slog.LevelWarn
	}
}
