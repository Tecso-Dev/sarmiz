package grpcserver

import (
	"context"
	"log/slog"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RecoveryUnaryInterceptor recovers panics from unary RPC handlers.
func RecoveryUnaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logPanic(logger, ctx, info.FullMethod, recovered)
				resp = nil
				err = status.Error(codes.Internal, "internal error")
			}
		}()

		return handler(ctx, req)
	}
}

// RecoveryStreamInterceptor recovers panics from streaming RPC handlers.
func RecoveryStreamInterceptor(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) (err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logPanic(logger, stream.Context(), info.FullMethod, recovered)
				err = status.Error(codes.Internal, "internal error")
			}
		}()

		return handler(srv, stream)
	}
}

func logPanic(logger *slog.Logger, ctx context.Context, method string, recovered any) {
	if logger == nil {
		return
	}

	attrs := []any{
		slog.String("grpc_method", method),
		slog.String("event", "grpc_panic_recovered"),
		slog.Any("panic_value", recovered),
		slog.String("panic_stack", string(debug.Stack())),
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

	logger.ErrorContext(ctx, "gRPC handler panic recovered", attrs...)
}
