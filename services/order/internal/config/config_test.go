package config

import (
	"testing"

	kitconfig "github.com/Tecso-Dev/sarmiz/libs/go/kit/config"
)

func TestLoadReadsServiceConfig(t *testing.T) {
	t.Setenv("SERVICE", "order")
	t.Setenv("ENV", "local")
	t.Setenv("GRPC_ADDR", ":50051")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("DATABASE_URL", "postgres://orders_app@localhost:55432/orders")

	cfg, err := kitconfig.Load[Config]()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Service != "order" || cfg.Env != "local" {
		t.Fatalf("Service/Env = %q/%q, want order/local", cfg.Service, cfg.Env)
	}
	if cfg.GRPCAddr != ":50051" || cfg.HTTPAddr != ":8080" {
		t.Fatalf("GRPCAddr/HTTPAddr = %q/%q, want :50051/:8080", cfg.GRPCAddr, cfg.HTTPAddr)
	}
	if cfg.DatabaseURL == "" {
		t.Fatal("DatabaseURL is empty")
	}
}

func TestLoadRejectsMissingRequiredVariable(t *testing.T) {
	t.Setenv("SERVICE", "order")
	t.Setenv("ENV", "local")
	t.Setenv("GRPC_ADDR", ":50051")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("DATABASE_URL", "")

	if _, err := kitconfig.Load[Config](); err == nil {
		t.Fatal("Load() error = nil, want missing DATABASE_URL error")
	}
}
