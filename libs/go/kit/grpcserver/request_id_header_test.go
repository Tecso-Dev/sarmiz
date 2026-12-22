package grpcserver

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

// The health service is used because its handler runs the interceptor chain;
// the hand-written blockService handler does not.
func TestRunEchoesRequestID(t *testing.T) {
	grpcAddr := freeAddr(t)

	srv := New(discardLogger())

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- srv.Run(ctx, grpcAddr, "") }()

	waitListening(t, grpcAddr)
	client := healthpb.NewHealthClient(newTestClient(t, grpcAddr))

	call := func(ctx context.Context) []string {
		t.Helper()

		var header metadata.MD
		_, err := client.Check(ctx, &healthpb.HealthCheckRequest{}, grpc.Header(&header))
		if err != nil {
			t.Fatalf("health check: %v", err)
		}
		return header.Get(requestIDHeader)
	}

	if got := call(ctx); len(got) != 1 || got[0] == "" {
		t.Errorf("generated request id = %v, want one non-empty value", got)
	}

	sent := metadata.AppendToOutgoingContext(ctx, requestIDHeader, "req-echo-1")
	if got := call(sent); len(got) != 1 || got[0] != "req-echo-1" {
		t.Errorf("echoed request id = %v, want [req-echo-1]", got)
	}

	cancel()

	select {
	case err := <-runDone:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}
