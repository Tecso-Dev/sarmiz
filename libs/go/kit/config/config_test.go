package config

import (
	"strings"
	"testing"
)

type testConfig struct {
	Service string `env:"SERVICE_NAME" required:"true"`
	Env     string `env:"APP_ENV"`
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("SERVICE_NAME", "order")
	t.Setenv("APP_ENV", "test")

	cfg, err := Load[testConfig]()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Service != "order" {
		t.Errorf("Service = %q, want %q", cfg.Service, "order")
	}
	if cfg.Env != "test" {
		t.Errorf("Env = %q, want %q", cfg.Env, "test")
	}
}

func TestLoadRejectsMissingRequiredVariable(t *testing.T) {
	t.Setenv("SERVICE_NAME", "")

	_, err := Load[testConfig]()
	if err == nil {
		t.Fatal("Load() error = nil, want missing-variable error")
	}
	if !strings.Contains(err.Error(), "SERVICE_NAME") {
		t.Errorf("error = %q, want variable name", err)
	}
}

func TestLoadAllowsMissingOptionalVariable(t *testing.T) {
	t.Setenv("SERVICE_NAME", "order")
	t.Setenv("APP_ENV", "")

	cfg, err := Load[testConfig]()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Env != "" {
		t.Errorf("Env = %q, want empty string", cfg.Env)
	}
}

type invalidConfig struct {
	Values []string `env:"APP_VALUES"`
}

func TestLoadRejectsUnsupportedFieldType(t *testing.T) {
	t.Setenv("APP_VALUES", "one,two")

	_, err := Load[invalidConfig]()
	if err == nil {
		t.Fatal("Load() error = nil, want unsupported-type error")
	}
	if !strings.Contains(err.Error(), "APP_VALUES") {
		t.Errorf("error = %q, want field name", err)
	}
}

type typedConfig struct {
	DatabaseURL    string
	MaxConnections int
	EnableMetrics  bool
}

func TestLoadConvertsFieldNamesAndTypes(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("MAX_CONNECTIONS", "10")
	t.Setenv("ENABLE_METRICS", "true")

	cfg, err := Load[typedConfig]()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DatabaseURL != "postgres://localhost/test" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.MaxConnections != 10 {
		t.Errorf("MaxConnections = %d, want 10", cfg.MaxConnections)
	}
	if !cfg.EnableMetrics {
		t.Error("EnableMetrics = false, want true")
	}
}

func TestLoadRejectsInvalidInteger(t *testing.T) {
	t.Setenv("SERVICE_NAME", "order")
	t.Setenv("MAX_CONNECTIONS", "many")

	_, err := Load[struct {
		MaxConnections int
	}]()
	if err == nil {
		t.Fatal("Load() error = nil, want invalid integer error")
	}
	if !strings.Contains(err.Error(), "MAX_CONNECTIONS") {
		t.Errorf("error = %q, want environment variable name", err)
	}
}
