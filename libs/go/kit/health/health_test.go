package health

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/test/bufconn"
)

func TestHandlerLivenessAlwaysPasses(t *testing.T) {
	t.Parallel()

	m := NewManager()
	m.Register("broken", func(context.Context) error { return errors.New("down") })
	m.SetDraining()

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestHandlerReadiness(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		setup    func(m *Manager)
		wantCode int
	}{
		{
			name:     "no checks",
			setup:    func(*Manager) {},
			wantCode: http.StatusOK,
		},
		{
			name: "passing check",
			setup: func(m *Manager) {
				m.Register("ok", func(context.Context) error { return nil })
			},
			wantCode: http.StatusOK,
		},
		{
			name: "failing check",
			setup: func(m *Manager) {
				m.Register("broken", func(context.Context) error { return errors.New("down") })
			},
			wantCode: http.StatusServiceUnavailable,
		},
		{
			name: "draining",
			setup: func(m *Manager) {
				m.Register("ok", func(context.Context) error { return nil })
				m.SetDraining()
			},
			wantCode: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := NewManager()
			tt.setup(m)

			rec := httptest.NewRecorder()
			m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))

			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestHandlerServesMetrics(t *testing.T) {
	t.Parallel()

	m := NewManager()

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got == "" {
		t.Fatal("Content-Type missing on /metrics")
	}
}

func TestReadyReturnsFirstError(t *testing.T) {
	t.Parallel()

	m := NewManager()
	m.Register("first", func(context.Context) error { return errors.New("first failure") })
	m.Register("second", func(context.Context) error {
		t.Error("second check must not run after the first failed")
		return nil
	})

	err := m.Ready(context.Background())
	if err == nil {
		t.Fatal("Ready() = nil, want error")
	}
	if got := err.Error(); got != `check "first": first failure` {
		t.Fatalf("error = %q", got)
	}
}

func TestReadyPassesContextToChecks(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}
	m := NewManager()
	m.Register("ctx", func(ctx context.Context) error {
		if ctx.Value(ctxKey{}) != "seen" {
			t.Error("check did not receive the request context")
		}
		return nil
	})

	ctx := context.WithValue(context.Background(), ctxKey{}, "seen")
	if err := m.Ready(ctx); err != nil {
		t.Fatalf("Ready() error: %v", err)
	}
}

func TestGRPCHealthMirrorsReadiness(t *testing.T) {
	t.Parallel()

	m := NewManager()
	m.Register("ok", func(context.Context) error { return nil })

	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	m.RegisterGRPC(srv)
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := healthpb.NewHealthClient(conn)

	resp, err := client.Check(context.Background(), &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("status = %v, want SERVING", resp.GetStatus())
	}

	m.SetDraining()
	resp, err = client.Check(context.Background(), &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("status = %v, want NOT_SERVING", resp.GetStatus())
	}
}
