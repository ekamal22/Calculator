package currency

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := LoadConfig(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		BaseURL: "https://api.frankfurter.dev", TTL: time.Hour, MaxStale: 168 * time.Hour,
		Timeout: 5 * time.Second, Backoff: 30 * time.Second,
	}
	if cfg != want {
		t.Errorf("defaults = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigReadsEveryVariable(t *testing.T) {
	cfg, err := LoadConfig(env(map[string]string{
		"RATES_BASE_URL":  "http://127.0.0.1:9000/",
		"RATES_TTL":       "10s",
		"RATES_MAX_STALE": "2m",
		"RATES_TIMEOUT":   "750ms",
		"RATES_BACKOFF":   "2s",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		BaseURL: "http://127.0.0.1:9000", TTL: 10 * time.Second, MaxStale: 2 * time.Minute,
		Timeout: 750 * time.Millisecond, Backoff: 2 * time.Second,
	}
	if cfg != want {
		t.Errorf("config = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		vars map[string]string
		want string // the variable the message must name
	}{
		{"relative url", map[string]string{"RATES_BASE_URL": "api.frankfurter.dev"}, "RATES_BASE_URL"},
		{"ftp url", map[string]string{"RATES_BASE_URL": "ftp://example.com"}, "RATES_BASE_URL"},
		{"no host", map[string]string{"RATES_BASE_URL": "https://"}, "RATES_BASE_URL"},
		{"query", map[string]string{"RATES_BASE_URL": "https://example.com/?a=1"}, "RATES_BASE_URL"},
		{"fragment", map[string]string{"RATES_BASE_URL": "https://example.com/#x"}, "RATES_BASE_URL"},
		{"credentials", map[string]string{"RATES_BASE_URL": "https://user:pw@example.com"}, "RATES_BASE_URL"},
		{"bad ttl", map[string]string{"RATES_TTL": "soon"}, "RATES_TTL"},
		{"zero ttl", map[string]string{"RATES_TTL": "0s"}, "RATES_TTL"},
		{"negative stale", map[string]string{"RATES_MAX_STALE": "-1h"}, "RATES_MAX_STALE"},
		{"bad timeout", map[string]string{"RATES_TIMEOUT": "5"}, "RATES_TIMEOUT"},
		{"bad backoff", map[string]string{"RATES_BACKOFF": "x"}, "RATES_BACKOFF"},
		{"stale shorter than ttl", map[string]string{"RATES_TTL": "2h", "RATES_MAX_STALE": "1h"}, "RATES_MAX_STALE"},
	}
	for _, c := range cases {
		_, err := LoadConfig(env(c.vars))
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not name %s", c.name, err, c.want)
		}
	}
}
