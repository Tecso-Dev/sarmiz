package config

import (
	"fmt"
	"os"
	"reflect"
	"strings"
)

// Load reads environment variables into a configuration struct.
// Required fields are marked with `required:"true"`.
// The `env` tag overrides the default environment variable name.
func Load[T any]() (T, error) {
	var cfg T

	value := reflect.ValueOf(&cfg).Elem()
	if value.Kind() != reflect.Struct {
		return cfg, fmt.Errorf("config: expected a struct, got %s", value.Kind())
	}

	typeOf := value.Type()

	for i := 0; i < value.NumField(); i++ {
		field := typeOf.Field(i)
		target := value.Field(i)

		if !target.CanSet() {
			continue
		}

		name := field.Tag.Get("env")
		if name == "" {
			name = strings.ToUpper(field.Name)
		}

		if target.Kind() != reflect.String {
			return cfg, fmt.Errorf(
				"config: field %s must be a string; unsupported type %s",
				field.Name,
				target.Kind(),
			)
		}

		raw, exists := os.LookupEnv(name)
		if !exists || strings.TrimSpace(raw) == "" {
			if field.Tag.Get("required") == "true" {
				return cfg, fmt.Errorf("config: required environment variable %s is missing", name)
			}
			continue
		}

		target.SetString(raw)
	}

	return cfg, nil
}

// MustLoad reads configuration and panics if validation fails.
// Use it at application startup, before starting any services.
func MustLoad[T any]() T {
	cfg, err := Load[T]()
	if err != nil {
		panic(err)
	}
	return cfg
}
