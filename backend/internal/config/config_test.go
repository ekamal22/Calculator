package config

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8080 || cfg.StaticDir != "" || cfg.LogLevel != slog.LevelInfo ||
		cfg.LogFormat != "text" || cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(env(map[string]string{
		"PORT": "9090", "STATIC_DIR": dir, "LOG_LEVEL": "DEBUG", "LOG_FORMAT": "json", "SHUTDOWN_TIMEOUT": "3s",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9090 || cfg.StaticDir != dir || cfg.LogLevel != slog.LevelDebug ||
		cfg.LogFormat != "json" || cfg.ShutdownTimeout != 3*time.Second {
		t.Errorf("unexpected config: %+v", cfg)
	}
	for in, want := range map[string]slog.Level{"info": slog.LevelInfo, "warn": slog.LevelWarn, "error": slog.LevelError} {
		c, err := Load(env(map[string]string{"LOG_LEVEL": in}))
		if err != nil || c.LogLevel != want {
			t.Errorf("LOG_LEVEL=%s: %v %v", in, c.LogLevel, err)
		}
	}
}

func TestLoadInvalid(t *testing.T) {
	file := t.TempDir() + "/f"
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]map[string]string{
		"PORT":             {"PORT": "abc"},
		"PORT low":         {"PORT": "0"},
		"PORT high":        {"PORT": "70000"},
		"STATIC_DIR":       {"STATIC_DIR": "/definitely/not/here"},
		"STATIC_DIR file":  {"STATIC_DIR": file},
		"LOG_LEVEL":        {"LOG_LEVEL": "loud"},
		"LOG_FORMAT":       {"LOG_FORMAT": "xml"},
		"SHUTDOWN_TIMEOUT": {"SHUTDOWN_TIMEOUT": "soon"},
		"SHUTDOWN zero":    {"SHUTDOWN_TIMEOUT": "0s"},
	}
	for name, m := range cases {
		_, err := Load(env(m))
		if err == nil {
			t.Errorf("%s: expected an error", name)
			continue
		}
		key := strings.Fields(name)[0]
		if !strings.Contains(err.Error(), key) {
			t.Errorf("%s: error %q does not name the variable", name, err)
		}
	}
}

func TestNewLogger(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		cfg := Defaults()
		cfg.LogFormat = format
		var buf bytes.Buffer
		cfg.NewLogger(&buf).Info("hello", "k", "v")
		out := buf.String()
		if !strings.Contains(out, "hello") || !strings.Contains(out, "k") {
			t.Errorf("%s logger wrote %q", format, out)
		}
		if format == "json" && !strings.HasPrefix(out, "{") {
			t.Errorf("json logger wrote %q", out)
		}
	}
}
