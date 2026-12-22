//go:build unix

package grpcserver

import (
	"context"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

func TestRunGracefulStopOnSIGTERM(t *testing.T) {
	grpcAddr := freeAddr(t)
	httpAddr := freeAddr(t)

	srv := New(discardLogger())
	svc := newBlockService()
	srv.RegisterService(&blockServiceDesc, svc)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	runDone := make(chan error, 1)
	go func() { runDone <- srv.Run(ctx, grpcAddr, httpAddr) }()

	waitListening(t, grpcAddr)

	conn := newTestClient(t, grpcAddr)
	rpcDone := make(chan error, 1)
	go func() { rpcDone <- callBlock(context.Background(), conn) }()

	select {
	case <-svc.started:
	case <-time.After(3 * time.Second):
		t.Fatal("RPC did not start")
	}

	// This signals the whole test binary, so this test must not call
	// t.Parallel() and no other test may depend on SIGTERM's default action.
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatalf("send SIGTERM: %v", err)
	}

	select {
	case err := <-runDone:
		t.Fatalf("Run returned while an RPC was in flight: %v", err)
	case <-time.After(300 * time.Millisecond):
	}

	svc.unblock()

	select {
	case err := <-rpcDone:
		if err != nil {
			t.Fatalf("in-flight RPC: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight RPC did not finish")
	}

	select {
	case err := <-runDone:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after graceful stop")
	}

	if !srv.Health().Draining() {
		t.Fatal("health manager not draining after shutdown")
	}
}
