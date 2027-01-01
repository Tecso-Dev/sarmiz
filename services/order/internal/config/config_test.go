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
	t.Setenv("NATS_URL", "nats://localhost:4222")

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
	if cfg.NATSURL != "nats://localhost:4222" {
		t.Fatalf("NATSURL = %q, want nats://localhost:4222", cfg.NATSURL)
	}
}

func TestLoadRejectsMissingRequiredVariable(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "DATABASE_URL",
			env: map[string]string{
				"SERVICE":      "order",
				"ENV":          "local",
				"GRPC_ADDR":    ":50051",
				"HTTP_ADDR":    ":8080",
				"DATABASE_URL": "",
				"NATS_URL":     "nats://localhost:4222",
			},
		},
		{
			name: "NATS_URL",
			env: map[string]string{
				"SERVICE":      "order",
				"ENV":          "local",
				"GRPC_ADDR":    ":50051",
				"HTTP_ADDR":    ":8080",
				"DATABASE_URL": "postgres://orders_app@localhost:55432/orders",
				"NATS_URL":     "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			if _, err := kitconfig.Load[Config](); err == nil {
				t.Fatalf("Load() error = nil, want missing %s error", tt.name)
			}
		})
	}
}
