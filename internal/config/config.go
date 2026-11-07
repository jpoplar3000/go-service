// Package config loads service configuration from the environment
// (Twelve-Factor III: store config in the environment).
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config holds all runtime configuration for the service.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port int
	// LogLevel is one of debug, info, warn, error.
	LogLevel slog.Level
	// Greeting is the word used by the hello endpoint.
	Greeting string
	// APIToken, when set, is required as a Bearer token on /api/* routes.
	// It is a secret: in Kubernetes it is synced from Vault by External Secrets.
	APIToken string
	// ShutdownDrain is how long the server keeps serving after SIGTERM while
	// reporting not-ready, giving load balancers time to stop sending traffic.
	ShutdownDrain time.Duration
	// ShutdownTimeout bounds how long in-flight requests get to finish.
	ShutdownTimeout time.Duration
}

// Load reads configuration from environment variables, applying defaults.
func Load() (Config, error) {
	return load(os.Getenv)
}

func load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:            8080,
		LogLevel:        slog.LevelInfo,
		Greeting:        "Hello",
		APIToken:        getenv("API_TOKEN"),
		ShutdownDrain:   5 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
	var errs []error

	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("PORT: invalid port %q", v))
		} else {
			cfg.Port = p
		}
	}
	if v := getenv("LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		}
	}
	if v := getenv("GREETING"); v != "" {
		cfg.Greeting = v
	}
	if v := getenv("SHUTDOWN_DRAIN"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			errs = append(errs, fmt.Errorf("SHUTDOWN_DRAIN: invalid duration %q", v))
		} else {
			cfg.ShutdownDrain = d
		}
	}
	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: invalid duration %q", v))
		} else {
			cfg.ShutdownTimeout = d
		}
	}

	return cfg, errors.Join(errs...)
}
