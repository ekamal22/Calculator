// Package config reads the core service settings from environment variables.
// Settings that belong to one feature (for example exchange rates) are loaded
// by that feature's own package, so adding a feature never edits this one.
package config

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the core settings.
type Config struct {
	// Port is the TCP listen port.
	Port int
	// StaticDir is the directory with the built frontend. Empty disables static
	// serving.
	StaticDir string
	// LogLevel is the minimum log level.
	LogLevel slog.Level
	// LogFormat is "text" or "json".
	LogFormat string
	// ShutdownTimeout is the grace period when stopping.
	ShutdownTimeout time.Duration
}

// Defaults returns the settings used when no environment variable is set.
func Defaults() Config {
	return Config{
		Port:            8080,
		LogLevel:        slog.LevelInfo,
		LogFormat:       "text",
		ShutdownTimeout: 10 * time.Second,
	}
}

// Load reads the settings through getenv (os.Getenv in production). An invalid
// value is an error that names the variable, so the process can refuse to start
// with a clear message.
func Load(getenv func(string) string) (Config, error) {
	cfg := Defaults()

	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("PORT must be an integer from 1 to 65535, got %q", v)
		}
		cfg.Port = p
	}

	if v := getenv("STATIC_DIR"); v != "" {
		info, err := os.Stat(v)
		if err != nil || !info.IsDir() {
			return Config{}, fmt.Errorf("STATIC_DIR %q is not a directory", v)
		}
		cfg.StaticDir = v
	}

	if v := getenv("LOG_LEVEL"); v != "" {
		switch strings.ToLower(v) {
		case "debug":
			cfg.LogLevel = slog.LevelDebug
		case "info":
			cfg.LogLevel = slog.LevelInfo
		case "warn":
			cfg.LogLevel = slog.LevelWarn
		case "error":
			cfg.LogLevel = slog.LevelError
		default:
			return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", v)
		}
	}

	if v := getenv("LOG_FORMAT"); v != "" {
		switch strings.ToLower(v) {
		case "text", "json":
			cfg.LogFormat = strings.ToLower(v)
		default:
			return Config{}, fmt.Errorf("LOG_FORMAT must be text or json, got %q", v)
		}
	}

	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration such as 10s, got %q", v)
		}
		cfg.ShutdownTimeout = d
	}
	return cfg, nil
}

// NewLogger builds the structured logger the settings describe.
func (c Config) NewLogger(w io.Writer) *slog.Logger {
	opts := &slog.HandlerOptions{Level: c.LogLevel}
	if c.LogFormat == "json" {
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}
