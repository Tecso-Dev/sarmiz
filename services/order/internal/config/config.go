// Package config loads the order service configuration from environment
// variables.
package config

// Config holds everything the order service needs at startup. Field names
// map to environment variables automatically: GRPCAddr becomes GRPC_ADDR.
type Config struct {
	Service     string `required:"true"`
	Env         string `required:"true"`
	GRPCAddr    string `required:"true"`
	HTTPAddr    string `required:"true"`
	DatabaseURL string `required:"true"`
}
