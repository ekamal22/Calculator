package currency

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// Provider is the source of exchange rates. The real implementation is
// Frankfurter; tests supply a fake, so nothing in the test suite touches the
// network.
type Provider interface {
	Fetch(ctx context.Context) (Quote, error)
}

const (
	// maxBody bounds what is read from the provider (D47).
	maxBody = 1 << 20
	// maxNameLength bounds a provider-supplied display name.
	maxNameLength = 64
)

var (
	codePattern = regexp.MustCompile(`^[A-Z]{3}$`)
	// A rate must arrive as a bare JSON number. A quoted or otherwise odd value
	// means the provider changed shape, which is a provider failure.
	ratePattern = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$`)
)

// Frankfurter reads the European Central Bank's daily reference rates from the
// Frankfurter API (https://frankfurter.dev). It needs no key.
type Frankfurter struct {
	baseURL string
	client  *http.Client
}

// NewFrankfurter returns a provider for cfg.BaseURL whose every call is bounded
// by cfg.Timeout.
func NewFrankfurter(cfg Config) *Frankfurter {
	return &Frankfurter{baseURL: cfg.BaseURL, client: &http.Client{Timeout: cfg.Timeout}}
}

// Fetch reads the latest rates (euro based, all currencies) and, as an optional
// extra, the currency names. Any failure of the rates call or any invalid
// payload is an error; a failed names call only leaves names empty, so codes
// are shown instead.
func (f *Frankfurter) Fetch(ctx context.Context) (Quote, error) {
	var latest struct {
		Base  string                     `json:"base"`
		Date  string                     `json:"date"`
		Rates map[string]json.RawMessage `json:"rates"`
	}
	if err := f.getJSON(ctx, "/v1/latest", &latest); err != nil {
		return Quote{}, fmt.Errorf("latest rates: %w", err)
	}
	if latest.Base != baseCurrency {
		return Quote{}, fmt.Errorf("latest rates: base is %q, want %s", latest.Base, baseCurrency)
	}
	if _, err := time.Parse("2006-01-02", latest.Date); err != nil {
		return Quote{}, fmt.Errorf("latest rates: date %q is not YYYY-MM-DD", latest.Date)
	}
	if len(latest.Rates) == 0 {
		return Quote{}, errors.New("latest rates: no rates")
	}
	// Rates stay decimal text until calc parses them exactly: they never pass
	// through float64.
	rates := make(map[string]calc.Number, len(latest.Rates))
	for code, raw := range latest.Rates {
		if !codePattern.MatchString(code) || code == baseCurrency {
			return Quote{}, fmt.Errorf("latest rates: unexpected currency code %q", code)
		}
		if !ratePattern.Match(raw) {
			return Quote{}, fmt.Errorf("latest rates: rate for %s is not a plain number", code)
		}
		rate, err := calc.Parse(string(raw))
		if err != nil || rate.Sign() <= 0 {
			return Quote{}, fmt.Errorf("latest rates: rate for %s is not a positive number", code)
		}
		rates[code] = rate
	}

	var names map[string]string
	if err := f.getJSON(ctx, "/v1/currencies", &names); err != nil {
		names = nil
	}
	return Quote{Date: latest.Date, Rates: rates, Names: cleanNames(names)}, nil
}

// cleanNames keeps only plausible names for plausible codes.
func cleanNames(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for code, name := range in {
		if codePattern.MatchString(code) && name != "" && len(name) <= maxNameLength {
			out[code] = name
		}
	}
	return out
}

func (f *Frankfurter) getJSON(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("provider answered HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(body) > maxBody {
		return errors.New("provider response is too large")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("provider response is not the expected JSON: %w", err)
	}
	// The whole body must be one JSON document: only whitespace may follow it. A
	// second value or stray text means the response is not what the provider
	// promises, so it is a provider failure rather than something to half read.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("provider response has data after the JSON document")
	}
	return nil
}
