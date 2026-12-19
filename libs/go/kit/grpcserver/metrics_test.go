package grpcserver

import (
	"context"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func histogramSampleCount(t *testing.T, vec *prometheus.HistogramVec, method string) uint64 {
	t.Helper()

	vec.WithLabelValues(method) // ensure the child exists before collecting

	metrics := make(chan prometheus.Metric, 16)
	vec.Collect(metrics)
	close(metrics)

	for m := range metrics {
		var pb dto.Metric
		if err := m.Write(&pb); err != nil {
			t.Fatalf("collect histogram: %v", err)
		}
		for _, label := range pb.GetLabel() {
			if label.GetName() == "method" && label.GetValue() == method {
				return pb.GetHistogram().GetSampleCount()
			}
		}
	}

	t.Fatalf("no histogram collected for method %q", method)
	return 0
}

func TestMetricsUnaryInterceptorRecordsSuccess(t *testing.T) {
	t.Parallel()

	const method = "/test.Metrics/Success"
	before := testutil.ToFloat64(grpcRequestsTotal.WithLabelValues(method, "OK"))

	_, err := MetricsUnaryInterceptor()(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: method,
	}, func(context.Context, any) (any, error) {
		return "resp", nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}

	after := testutil.ToFloat64(grpcRequestsTotal.WithLabelValues(method, "OK"))
	if after-before != 1 {
		t.Fatalf("counter increase = %v, want 1", after-before)
	}
}

func TestMetricsUnaryInterceptorRecordsErrorCode(t *testing.T) {
	t.Parallel()

	const method = "/test.Metrics/Failure"
	before := testutil.ToFloat64(grpcRequestsTotal.WithLabelValues(method, "NotFound"))

	_, err := MetricsUnaryInterceptor()(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: method,
	}, func(context.Context, any) (any, error) {
		return nil, status.Error(codes.NotFound, "missing")
	})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status.Code(err) = %v, want %v", status.Code(err), codes.NotFound)
	}

	after := testutil.ToFloat64(grpcRequestsTotal.WithLabelValues(method, "NotFound"))
	if after-before != 1 {
		t.Fatalf("counter increase = %v, want 1", after-before)
	}
}

func TestMetricsUnaryInterceptorRecordsDuration(t *testing.T) {
	t.Parallel()

	const method = "/test.Metrics/Duration"
	before := histogramSampleCount(t, grpcHandlingSeconds, method)

	_, err := MetricsUnaryInterceptor()(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: method,
	}, func(context.Context, any) (any, error) {
		return nil, nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}

	after := histogramSampleCount(t, grpcHandlingSeconds, method)
	if after != before+1 {
		t.Fatalf("sample count = %d, want %d", after, before+1)
	}
}

func TestMetricsStreamInterceptorRecords(t *testing.T) {
	t.Parallel()

	const method = "/test.Metrics/Stream"
	before := testutil.ToFloat64(grpcRequestsTotal.WithLabelValues(method, "OK"))

	stream := &testServerStream{ctx: context.Background()}
	err := MetricsStreamInterceptor()(nil, stream, &grpc.StreamServerInfo{
		FullMethod: method,
	}, func(any, grpc.ServerStream) error {
		return nil
	})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}

	after := testutil.ToFloat64(grpcRequestsTotal.WithLabelValues(method, "OK"))
	if after-before != 1 {
		t.Fatalf("counter increase = %v, want 1", after-before)
	}
}
