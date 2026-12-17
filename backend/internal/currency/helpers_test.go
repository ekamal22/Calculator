package currency

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// t0 is the fixed start of every fake clock.
var t0 = time.Date(2026, 12, 17, 9, 14, 3, 0, time.UTC)

// fakeClock is a clock the test moves by hand.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *fakeClock { return &fakeClock{t: t0} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// fakeProvider is a Provider whose answers and timing the test controls. It
// counts calls, so a test can prove how often the provider was consulted.
type fakeProvider struct {
	mu      sync.Mutex
	calls   int
	quote   Quote
	err     error
	gate    chan struct{} // when set, Fetch waits for it to be closed
	started chan struct{} // when set, Fetch signals each call start (buffered)
}

func newProvider(q Quote) *fakeProvider { return &fakeProvider{quote: q} }

func (p *fakeProvider) Fetch(ctx context.Context) (Quote, error) {
	p.mu.Lock()
	p.calls++
	gate, started, q, err := p.gate, p.started, p.quote, p.err
	p.mu.Unlock()
	if started != nil {
		started <- struct{}{}
	}
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return Quote{}, ctx.Err()
		}
	}
	return q, err
}

func (p *fakeProvider) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func (p *fakeProvider) SetError(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.err = err
}

func (p *fakeProvider) SetQuote(q Quote) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.quote = q
}

var errProviderDown = errors.New("provider down")

func rate(t testing.TB, s string) calc.Number {
	t.Helper()
	n, err := calc.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return n
}

// testQuote is a small, fixed quote. The numbers are the ECB reference rates of
// 2026-12-16 for the currencies used, plus KWD (three decimals) with an
// illustrative rate.
func testQuote(t testing.TB) Quote {
	t.Helper()
	return Quote{
		Date: "2026-12-16",
		Rates: map[string]calc.Number{
			"USD": rate(t, "1.0704"),
			"JPY": rate(t, "173.42"),
			"GBP": rate(t, "0.83885"),
			"KWD": rate(t, "0.33"),
		},
		Names: map[string]string{
			"EUR": "Euro", "USD": "United States Dollar", "JPY": "Japanese Yen",
			"GBP": "British Pound", "KWD": "Kuwaiti Dinar",
		},
	}
}

func testConfig() Config {
	cfg := DefaultConfig()
	cfg.Timeout = time.Second
	return cfg
}

// newTestService wires a Service to a fake provider and clock.
func newTestService(t testing.TB) (*Service, *fakeProvider, *fakeClock) {
	t.Helper()
	provider := newProvider(testQuote(t))
	clock := newClock()
	source := NewSource(provider, testConfig(), clock.Now, nil)
	return NewService(source), provider, clock
}
