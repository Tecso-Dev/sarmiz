package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Load reads environment variables into a configuration struct.
// Required fields are marked with `required:"true"`.
// The `env` tag overrides the default environment variable name.
// There is no default tag: an unset optional field keeps its zero value.
// A time.Duration is written with a unit, for example "5s".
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
			name = envName(field.Name)
		}

		raw, exists := os.LookupEnv(name)
		if !exists || strings.TrimSpace(raw) == "" {
			if field.Tag.Get("required") == "true" {
				return cfg, fmt.Errorf("config: required environment variable %s is missing", name)
			}
			continue
		}

		if err := setValue(target, raw); err != nil {
			return cfg, fmt.Errorf("config: environment variable %s: %w", name, err)
		}
	}

	return cfg, nil
}

func envName(name string) string {
	var result strings.Builder

	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			prev := rune(name[i-1])
			nextIsLower := i+1 < len(name) && unicode.IsLower(rune(name[i+1]))

			if unicode.IsLower(prev) || unicode.IsDigit(prev) ||
				(unicode.IsUpper(prev) && nextIsLower) {
				result.WriteByte('_')
			}
		}

		result.WriteRune(unicode.ToUpper(r))
	}

	return result.String()
}

func setValue(target reflect.Value, raw string) error {
	// time.Duration is an int64 underneath, so it must be checked by type first.
	if target.Type() == reflect.TypeOf(time.Duration(0)) {
		value, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("expected a duration such as 5s: %w", err)
		}
		target.SetInt(int64(value))
		return nil
	}

	switch target.Kind() {
	case reflect.String:
		target.SetString(raw)
	case reflect.Bool:
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("expected a boolean: %w", err)
		}
		target.SetBool(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value, err := strconv.ParseInt(raw, 10, target.Type().Bits())
		if err != nil {
			return fmt.Errorf("expected an integer: %w", err)
		}
		target.SetInt(value)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value, err := strconv.ParseUint(raw, 10, target.Type().Bits())
		if err != nil {
			return fmt.Errorf("expected an unsigned integer: %w", err)
		}
		target.SetUint(value)
	default:
		return fmt.Errorf("unsupported field type %s", target.Kind())
	}

	return nil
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
