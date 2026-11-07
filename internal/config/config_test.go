package config

import (
	"log/slog"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(env(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 || cfg.LogLevel != slog.LevelInfo || cfg.Greeting != "Hello" ||
		cfg.APIToken != "" || cfg.ShutdownDrain != 5*time.Second || cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := load(env(map[string]string{
		"PORT":             "9090",
		"LOG_LEVEL":        "debug",
		"GREETING":         "Howdy",
		"API_TOKEN":        "s3cret",
		"SHUTDOWN_DRAIN":   "0s",
		"SHUTDOWN_TIMEOUT": "30s",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Config{Port: 9090, LogLevel: slog.LevelDebug, Greeting: "Howdy", APIToken: "s3cret",
		ShutdownDrain: 0, ShutdownTimeout: 30 * time.Second}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadInvalid(t *testing.T) {
	tests := map[string]map[string]string{
		"port not a number": {"PORT": "abc"},
		"port out of range": {"PORT": "70000"},
		"bad log level":     {"LOG_LEVEL": "loud"},
		"bad drain":         {"SHUTDOWN_DRAIN": "soon"},
		"negative drain":    {"SHUTDOWN_DRAIN": "-1s"},
		"zero timeout":      {"SHUTDOWN_TIMEOUT": "0s"},
	}
	for name, vars := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := load(env(vars)); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
