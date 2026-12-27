// Package config loads and validates process configuration from the environment.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	defaultHTTPAddr        = ":8080"
	defaultShutdownTimeout = 10 * time.Second
)

// Config is everything the HTTP server and migration command need to start.
type Config struct {
	// HTTPAddr is the listen address (env ADDR, default ":8080").
	HTTPAddr string
	// DBHost is the PostgreSQL connection string; required (env DB_HOST).
	DBHost string
	// ShutdownTimeout bounds how long in-flight requests may take to finish on SIGTERM.
	ShutdownTimeout time.Duration
}

// Load reads Config from the process environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:        envOr("ADDR", defaultHTTPAddr),
		DBHost:          strings.TrimSpace(os.Getenv("DB_HOST")),
		ShutdownTimeout: defaultShutdownTimeout,
	}
	if cfg.DBHost == "" {
		return Config{}, fmt.Errorf("config: DB_HOST is required")
	}
	if raw := strings.TrimSpace(os.Getenv("SHUTDOWN_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("config: SHUTDOWN_TIMEOUT %q: %w", raw, err)
		}
		cfg.ShutdownTimeout = d
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
