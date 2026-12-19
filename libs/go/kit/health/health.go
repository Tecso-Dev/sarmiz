package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Check reports whether one dependency is ready.
type Check func(ctx context.Context) error

type namedCheck struct {
	name  string
	check Check
}

// Manager tracks readiness checks and the draining state used during
// graceful shutdown.
type Manager struct {
	mu       sync.RWMutex
	checks   []namedCheck
	draining bool
}

// NewManager creates a health manager without checks.
func NewManager() *Manager {
	return &Manager{}
}

// Register adds a readiness check. Checks run in registration order and
// the first failure makes the service not ready.
func (m *Manager) Register(name string, check Check) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checks = append(m.checks, namedCheck{name: name, check: check})
}

// SetDraining makes readiness fail. Graceful shutdown calls it so load
// balancers stop sending traffic before in-flight requests finish.
func (m *Manager) SetDraining() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.draining = true
}

// Draining reports whether the manager is draining.
func (m *Manager) Draining() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.draining
}

// Ready runs all checks and returns the first error, or nil when the
// service is ready.
func (m *Manager) Ready(ctx context.Context) error {
	m.mu.RLock()
	draining := m.draining
	checks := slices.Clone(m.checks)
	m.mu.RUnlock()

	if draining {
		return errors.New("service is draining")
	}

	for _, c := range checks {
		if err := c.check(ctx); err != nil {
			return fmt.Errorf("check %q: %w", c.name, err)
		}
	}

	return nil
}

// Handler returns an http.Handler serving /healthz (liveness),
// /readyz (readiness) and /metrics (Prometheus).
func (m *Manager) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", m.handleLiveness)
	mux.HandleFunc("GET /readyz", m.handleReadiness)
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
}

// RegisterGRPC registers the standard gRPC health service. Its status
// mirrors /readyz: SERVING when all checks pass, NOT_SERVING otherwise.
func (m *Manager) RegisterGRPC(s *grpc.Server) {
	healthpb.RegisterHealthServer(s, &grpcHealthServer{manager: m})
}

func (m *Manager) handleLiveness(w http.ResponseWriter, _ *http.Request) {
	writeStatus(w, http.StatusOK, "pass", "")
}

func (m *Manager) handleReadiness(w http.ResponseWriter, r *http.Request) {
	if err := m.Ready(r.Context()); err != nil {
		writeStatus(w, http.StatusServiceUnavailable, "fail", err.Error())
		return
	}
	writeStatus(w, http.StatusOK, "pass", "")
}

type statusResponse struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func writeStatus(w http.ResponseWriter, code int, status, errMsg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(statusResponse{Status: status, Error: errMsg})
}

type grpcHealthServer struct {
	healthpb.UnimplementedHealthServer
	manager *Manager
}

func (s *grpcHealthServer) Check(ctx context.Context, _ *healthpb.HealthCheckRequest,
) (*healthpb.HealthCheckResponse, error) {
	status := healthpb.HealthCheckResponse_NOT_SERVING
	if err := s.manager.Ready(ctx); err == nil {
		status = healthpb.HealthCheckResponse_SERVING
	}

	return &healthpb.HealthCheckResponse{Status: status}, nil
}
