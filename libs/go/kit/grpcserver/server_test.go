package grpcserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type blockService struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newBlockService() *blockService {
	return &blockService{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
}

func (s *blockService) unblock() {
	s.once.Do(func() { close(s.release) })
}

func (s *blockService) Block(ctx context.Context) error {
	select {
	case s.started <- struct{}{}:
	default:
	}

	select {
	case <-s.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

var blockServiceDesc = grpc.ServiceDesc{
	ServiceName: "sarmiz.test.block.v1.Block",
	HandlerType: (*any)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Block",
			Handler: func(srv any, ctx context.Context, dec func(any) error,
				_ grpc.UnaryServerInterceptor,
			) (any, error) {
				req := new(emptypb.Empty)
				if err := dec(req); err != nil {
					return nil, err
				}
				if err := srv.(*blockService).Block(ctx); err != nil {
					return nil, err
				}
				return &emptypb.Empty{}, nil
			},
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "sarmiz/test/block/v1/block.proto",
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func freeAddr(t *testing.T) string {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := lis.Addr().String()
	if err := lis.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	return addr
}

func waitListening(t *testing.T, addr string) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("server not listening on %s", addr)
}

func newTestClient(t *testing.T, addr string) *grpc.ClientConn {
	t.Helper()

	conn, err := grpc.NewClient("passthrough:///"+addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func callBlock(ctx context.Context, conn *grpc.ClientConn) error {
	return conn.Invoke(ctx, "/sarmiz.test.block.v1.Block/Block",
		&emptypb.Empty{}, &emptypb.Empty{},
	)
}

func TestRunServesRPCAndHealthEndpoints(t *testing.T) {
	grpcAddr := freeAddr(t)
	httpAddr := freeAddr(t)

	srv := New(discardLogger())
	svc := newBlockService()
	svc.unblock()
	srv.RegisterService(&blockServiceDesc, svc)
	srv.Health().Register("broken", func(context.Context) error {
		return errors.New("dependency down")
	})

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- srv.Run(ctx, grpcAddr, httpAddr) }()

	waitListening(t, grpcAddr)

	conn := newTestClient(t, grpcAddr)
	if err := callBlock(ctx, conn); err != nil {
		t.Fatalf("callBlock: %v", err)
	}

	healthzResp, err := http.Get("http://" + httpAddr + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	// Drain to EOF before closing: an unread body leaves the transport
	// dialing and abandoning a second connection, whose StateNew state
	// stalls graceful shutdown (golang/go#22682, see Server.shutdown).
	_, _ = io.Copy(io.Discard, healthzResp.Body)
	_ = healthzResp.Body.Close()
	if healthzResp.StatusCode != http.StatusOK {
		t.Fatalf("/healthz status = %d, want %d", healthzResp.StatusCode, http.StatusOK)
	}

	readyzResp, err := http.Get("http://" + httpAddr + "/readyz")
	if err != nil {
		t.Fatalf("GET /readyz: %v", err)
	}
	_, _ = io.Copy(io.Discard, readyzResp.Body)
	_ = readyzResp.Body.Close()
	if readyzResp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("/readyz status = %d, want %d", readyzResp.StatusCode, http.StatusServiceUnavailable)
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

	if !srv.Health().Draining() {
		t.Fatal("health manager not draining after shutdown")
	}
}

func TestRunSkipsHTTPWhenAddrEmpty(t *testing.T) {
	grpcAddr := freeAddr(t)

	srv := New(discardLogger())
	svc := newBlockService()
	svc.unblock()
	srv.RegisterService(&blockServiceDesc, svc)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- srv.Run(ctx, grpcAddr, "") }()

	waitListening(t, grpcAddr)

	conn := newTestClient(t, grpcAddr)
	if err := callBlock(ctx, conn); err != nil {
		t.Fatalf("callBlock: %v", err)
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

func TestRunShutdownTimeoutForcesStop(t *testing.T) {
	grpcAddr := freeAddr(t)

	srv := New(discardLogger(), WithShutdownTimeout(200*time.Millisecond))
	svc := newBlockService()
	srv.RegisterService(&blockServiceDesc, svc)
	t.Cleanup(svc.unblock)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- srv.Run(ctx, grpcAddr, "") }()

	waitListening(t, grpcAddr)

	conn := newTestClient(t, grpcAddr)
	rpcDone := make(chan error, 1)
	go func() { rpcDone <- callBlock(context.Background(), conn) }()

	select {
	case <-svc.started:
	case <-time.After(3 * time.Second):
		t.Fatal("RPC did not start")
	}

	cancel()

	select {
	case err := <-runDone:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after forced stop")
	}

	select {
	case err := <-rpcDone:
		if err == nil {
			t.Fatal("in-flight RPC should have failed after forced stop")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight RPC did not terminate")
	}
}

func TestRunShutdownForcesCloseOnStragglerConnection(t *testing.T) {
	grpcAddr := freeAddr(t)
	httpAddr := freeAddr(t)

	srv := New(discardLogger(), WithShutdownTimeout(200*time.Millisecond))

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- srv.Run(ctx, grpcAddr, httpAddr) }()

	waitListening(t, httpAddr)

	// Dial without sending a request: the connection sits in StateNew,
	// the state net/http only retires after its 5s grace period.
	straggler, err := net.Dial("tcp", httpAddr)
	if err != nil {
		t.Fatalf("dial http: %v", err)
	}
	t.Cleanup(func() { _ = straggler.Close() })
	// Give the server a moment to accept it before shutdown starts, so
	// the test does not race the accept loop.
	time.Sleep(100 * time.Millisecond)

	cancel()

	select {
	case err := <-runDone:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}

	// The forced Close must have closed the straggler right away; without
	// it the connection would survive until the 5s grace period ends.
	_ = straggler.SetReadDeadline(time.Now().Add(1 * time.Second))
	if _, err := straggler.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("straggler connection not closed after shutdown: %v", err)
	}
}
