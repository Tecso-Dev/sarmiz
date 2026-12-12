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
	Port int `env:"APP_PORT"`
}

func TestLoadRejectsUnsupportedFieldType(t *testing.T) {
	t.Setenv("APP_PORT", "")

	_, err := Load[invalidConfig]()
	if err == nil {
		t.Fatal("Load() error = nil, want unsupported-type error")
	}
	if !strings.Contains(err.Error(), "Port") {
		t.Errorf("error = %q, want field name", err)
	}
}
