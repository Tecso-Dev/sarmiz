package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/Tecso-Dev/sarmiz/libs/go/kit/health"
	"google.golang.org/grpc"
)

// DefaultShutdownTimeout bounds how long Run waits for in-flight RPCs
// before forcing the server down.
const DefaultShutdownTimeout = 25 * time.Second

// Server wraps grpc.Server with the kit interceptor chain, a health
// manager and graceful shutdown.
type Server struct {
	*grpc.Server
	logger          *slog.Logger
	healthManager   *health.Manager
	shutdownTimeout time.Duration
}

// Option customizes the server.
type Option func(*Server)

// WithShutdownTimeout overrides DefaultShutdownTimeout.
func WithShutdownTimeout(d time.Duration) Option {
	return func(s *Server) { s.shutdownTimeout = d }
}

// New creates a gRPC server with the standard interceptor chain: request
// id, metrics, logging, panic recovery and input validation, outermost
// first. Recovery stays outside validation and the handler so a panicking
// handler still produces a log line and a metrics sample with code Internal,
// and validation runs innermost so an invalid request is logged and counted
// with code InvalidArgument before the handler is called.
//
// The server always carries a health manager; register readiness checks
// with srv.Health().Register. Pass a non-nil logger; nil falls back to
// slog.Default().
func New(logger *slog.Logger, opts ...Option) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	srv := &Server{
		logger:          logger,
		healthManager:   health.NewManager(),
		shutdownTimeout: DefaultShutdownTimeout,
	}
	for _, opt := range opts {
		opt(srv)
	}

	srv.Server = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			RequestIDUnaryInterceptor(),
			MetricsUnaryInterceptor(),
			LoggingUnaryInterceptor(logger),
			RecoveryUnaryInterceptor(logger),
			ValidationUnaryInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			RequestIDStreamInterceptor(),
			MetricsStreamInterceptor(),
			LoggingStreamInterceptor(logger),
			RecoveryStreamInterceptor(logger),
			ValidationStreamInterceptor(),
		),
	)
	srv.healthManager.RegisterGRPC(srv.Server)

	return srv
}

// Health returns the server's health manager.
func (s *Server) Health() *health.Manager {
	return s.healthManager
}

// Run serves gRPC on grpcAddr and, when httpAddr is not empty, the
// health and metrics endpoints on httpAddr. It blocks until ctx is done
// and then drains: readiness starts failing, in-flight RPCs finish, and
// both servers stop. Graceful stop is bounded by the shutdown timeout;
// after it the servers are forced down.
func (s *Server) Run(ctx context.Context, grpcAddr, httpAddr string) error {
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("grpcserver: listen %s: %w", grpcAddr, err)
	}

	var httpSrv *http.Server
	var httpLis net.Listener
	if httpAddr != "" {
		httpLis, err = net.Listen("tcp", httpAddr)
		if err != nil {
			return fmt.Errorf("grpcserver: listen %s: %w", httpAddr, err)
		}
		httpSrv = &http.Server{
			Handler:           s.healthManager.Handler(),
			ReadHeaderTimeout: 5 * time.Second,
		}
	}

	serveErr := make(chan error, 2)
	go func() { serveErr <- s.Serve(grpcLis) }()
	if httpSrv != nil {
		go func() { serveErr <- httpSrv.Serve(httpLis) }()
	}

	s.logger.Info("server listening",
		slog.String("grpc_addr", grpcAddr),
		slog.String("http_addr", httpAddr),
	)

	select {
	case <-ctx.Done():
	case err := <-serveErr:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("grpcserver: serve: %w", err)
		}
	}

	s.shutdown(httpSrv)
	return nil
}

func (s *Server) shutdown(httpSrv *http.Server) {
	s.logger.Info("server shutting down", slog.String("event", "server_shutdown_started"))

	s.healthManager.SetDraining()

	stopped := make(chan struct{})
	go func() {
		s.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		s.logger.Info("grpc server stopped gracefully")
	case <-time.After(s.shutdownTimeout):
		s.Stop()
		s.logger.Warn("grpc graceful stop timed out, forced stop")
	}

	if httpSrv == nil {
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		s.logger.Warn("http server shutdown failed", slog.String("error", err.Error()))
		// net/http only retires a connection that was accepted but never
		// sent a request (StateNew) after a hardcoded 5s grace
		// (golang/go#22682), so a port scanner or TCP-only probe can stall
		// Shutdown past its deadline. Close forces those stragglers down
		// instead of leaving them to their own deadlines.
		_ = httpSrv.Close()
		return
	}

	s.logger.Info("http server stopped", slog.String("event", "server_shutdown_complete"))
}
