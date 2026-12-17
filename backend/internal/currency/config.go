// Package currency is Currency mode's domain code: the exchange-rate provider,
// the cache that serves it, and the conversion. It imports only calc and
// apperr, and never the expression engine.
package currency

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Config holds the exchange-rate settings. The package owns and loads them, so
// adding Currency mode changes no shared configuration code.
type Config struct {
	// BaseURL is the provider's base URL, without a trailing slash.
	BaseURL string
	// TTL is how long a fetched snapshot is fresh.
	TTL time.Duration
	// MaxStale is the longest a snapshot may be served after refreshes fail.
	// Ages are counted from the time the service fetched it.
	MaxStale time.Duration
	// Timeout bounds each call to the provider.
	Timeout time.Duration
	// Backoff is how long the provider is left alone after a failed refresh.
	Backoff time.Duration
}

// DefaultConfig returns the settings used when no variable is set.
func DefaultConfig() Config {
	return Config{
		BaseURL:  "https://api.frankfurter.dev",
		TTL:      time.Hour,
		MaxStale: 168 * time.Hour,
		Timeout:  5 * time.Second,
		Backoff:  30 * time.Second,
	}
}

// LoadConfig reads RATES_BASE_URL, RATES_TTL, RATES_MAX_STALE, RATES_TIMEOUT and
// RATES_BACKOFF through getenv. An invalid value is an error that names the
// variable, so the process can refuse to start with a clear message.
func LoadConfig(getenv func(string) string) (Config, error) {
	cfg := DefaultConfig()

	if v := getenv("RATES_BASE_URL"); v != "" {
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
			u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return Config{}, fmt.Errorf("RATES_BASE_URL must be an absolute http or https URL without credentials, query or fragment, got %q", v)
		}
		cfg.BaseURL = strings.TrimRight(v, "/")
	}

	for _, d := range []struct {
		name string
		dst  *time.Duration
	}{
		{"RATES_TTL", &cfg.TTL},
		{"RATES_MAX_STALE", &cfg.MaxStale},
		{"RATES_TIMEOUT", &cfg.Timeout},
		{"RATES_BACKOFF", &cfg.Backoff},
	} {
		v := getenv(d.name)
		if v == "" {
			continue
		}
		parsed, err := time.ParseDuration(v)
		if err != nil || parsed <= 0 {
			return Config{}, fmt.Errorf("%s must be a positive duration such as 30s or 1h, got %q", d.name, v)
		}
		*d.dst = parsed
	}

	if cfg.MaxStale < cfg.TTL {
		return Config{}, fmt.Errorf("RATES_MAX_STALE (%s) must not be shorter than RATES_TTL (%s)", cfg.MaxStale, cfg.TTL)
	}
	return cfg, nil
}
