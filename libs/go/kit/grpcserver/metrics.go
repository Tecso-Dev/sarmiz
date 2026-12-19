package grpcserver

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var (
	grpcRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_server_requests_total",
			Help: "Total number of gRPC requests by method and status code.",
		},
		[]string{"method", "code"},
	)
	grpcHandlingSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_server_handling_seconds",
			Help:    "gRPC request handling duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)
)

func init() {
	prometheus.MustRegister(grpcRequestsTotal, grpcHandlingSeconds)
}

// MetricsUnaryInterceptor records rate, errors and duration for unary RPCs.
func MetricsUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		recordRPC(info.FullMethod, err, time.Since(start))
		return resp, err
	}
}

// MetricsStreamInterceptor records rate, errors and duration for streaming RPCs.
func MetricsStreamInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()
		err := handler(srv, stream)
		recordRPC(info.FullMethod, err, time.Since(start))
		return err
	}
}

func recordRPC(method string, err error, duration time.Duration) {
	grpcRequestsTotal.WithLabelValues(method, status.Code(err).String()).Inc()
	grpcHandlingSeconds.WithLabelValues(method).Observe(duration.Seconds())
}
