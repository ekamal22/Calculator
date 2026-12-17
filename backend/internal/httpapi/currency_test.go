package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"github.com/ekamal22/Calculator/backend/internal/calc"
	"github.com/ekamal22/Calculator/backend/internal/currency"
)

var fixtureTime = time.Date(2026, 12, 17, 9, 14, 3, 0, time.UTC)

// fixtureClock is a clock the tests move by hand.
type fixtureClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fixtureClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fixtureClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// fixtureProvider is a rate provider with fixed rates that can be made to fail.
type fixtureProvider struct {
	mu  sync.Mutex
	err error
}

func (p *fixtureProvider) fail(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.err = err
}

func (p *fixtureProvider) Fetch(context.Context) (currency.Quote, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return currency.Quote{}, p.err
	}
	rates := map[string]calc.Number{}
	for code, text := range map[string]string{"USD": "1.0704", "JPY": "173.42", "GBP": "0.83885", "KWD": "0.33"} {
		n, err := calc.Parse(text)
		if err != nil {
			return currency.Quote{}, err
		}
		rates[code] = n
	}
	return currency.Quote{
		Date:  "2026-12-16",
		Rates: rates,
		Names: map[string]string{
			"EUR": "Euro", "USD": "United States Dollar", "JPY": "Japanese Yen",
			"GBP": "British Pound", "KWD": "Kuwaiti Dinar",
		},
	}, nil
}

// currencyService builds the real service over the fixture provider, in the
// state a contract case assumes: fresh rates, rates served from a stale cache
// after the provider failed, or no usable rates at all.
func currencyService(t *testing.T, state string) (*currency.Service, *fixtureProvider, *fixtureClock) {
	t.Helper()
	provider := &fixtureProvider{}
	clock := &fixtureClock{t: fixtureTime}
	cfg := currency.DefaultConfig()
	source := currency.NewSource(provider, cfg, clock.Now, nil)
	svc := currency.NewService(source)
	switch state {
	case "fresh":
	case "stale":
		if _, err := svc.Currencies(context.Background()); err != nil {
			t.Fatal(err)
		}
		clock.Advance(2 * time.Hour) // past the TTL, far inside the stale limit
		provider.fail(errors.New("provider down"))
	case "unavailable":
		provider.fail(errors.New("provider down"))
	default:
		t.Fatalf("unknown contract state %q", state)
	}
	return svc, provider, clock
}

func currencyFixtureHandler(t *testing.T, state string) http.Handler {
	svc, _, _ := currencyService(t, state)
	return NewHandler(Options{Features: []Feature{NewCurrency(svc)}})
}

func init() {
	registerFixture("currencies.json", currencyFixtureHandler)
	registerFixture("convert.json", currencyFixtureHandler)
}

// A fake service for the tests that are about HTTP rather than currency maths.
type fakeCurrencyService struct {
	list    currency.CurrencyList
	conv    currency.Conversion
	err     error
	mu      sync.Mutex
	warmed  int
	lastReq [3]string
}

func (f *fakeCurrencyService) Currencies(context.Context) (currency.CurrencyList, error) {
	return f.list, f.err
}

func (f *fakeCurrencyService) Convert(_ context.Context, amount, from, to string) (currency.Conversion, error) {
	f.mu.Lock()
	f.lastReq = [3]string{amount, from, to}
	f.mu.Unlock()
	return f.conv, f.err
}

func (f *fakeCurrencyService) Warm(context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.warmed++
}

func currencyHandler(svc CurrencyService) http.Handler {
	return NewHandler(Options{Features: []Feature{NewCurrency(svc)}})
}

func TestCurrencyResponsesAreShapedFromTheService(t *testing.T) {
	// A time in another zone must be sent as UTC.
	zone := time.FixedZone("UTC+3", 3*3600)
	svc := &fakeCurrencyService{
		list: currency.CurrencyList{
			Currencies: []currency.Currency{{Code: "EUR", Name: "Euro"}, {Code: "USD", Name: "US Dollar"}},
			RateDate:   "2026-12-16", Stale: true,
		},
		conv: currency.Conversion{
			Amount: "250", From: "USD", To: "EUR", Rate: "0.93423", Result: "233.56",
			RateDate: "2026-12-16", FetchedAt: time.Date(2026, 12, 17, 12, 14, 3, 0, zone), Stale: true,
		},
	}
	h := currencyHandler(svc)

	rec := do(h, http.MethodGet, "/api/v1/currencies", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("currencies = %d %s", rec.Code, rec.Body.String())
	}
	var list currenciesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Currencies) != 2 || list.Currencies[1].Code != "USD" || list.RateDate != "2026-12-16" ||
		!list.Stale || list.Source != currency.SourceName {
		t.Errorf("list = %+v", list)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}

	rec = postJSON(h, "/api/v1/convert", `{"amount":"250","from":"usd","to":"EUR"}`)
	var got convertResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("convert = %d %s (%v)", rec.Code, rec.Body.String(), err)
	}
	if got.FetchedAt != "2026-12-17T09:14:03Z" || !got.Stale || got.Source != currency.SourceName ||
		got.Result != "233.56" || got.Rate != "0.93423" {
		t.Errorf("convert = %+v", got)
	}
	// The handler hands the request fields to the service untouched: trimming,
	// case and validation belong to the currency package.
	if svc.lastReq != [3]string{"250", "usd", "EUR"} {
		t.Errorf("service saw %v", svc.lastReq)
	}
}

func TestConvertAcceptsANumericAmountAsText(t *testing.T) {
	svc := &fakeCurrencyService{}
	postJSON(currencyHandler(svc), "/api/v1/convert", `{"amount":12.50,"from":"EUR","to":"USD"}`)
	if svc.lastReq[0] != "12.50" {
		t.Errorf("amount reached the service as %q, want the original text 12.50", svc.lastReq[0])
	}
}

func TestCurrencyErrorsMapToStatuses(t *testing.T) {
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{apperr.New(apperr.KindInvalidInput, currency.CodeInvalidAmount, "bad amount"), 400, "INVALID_AMOUNT"},
		{apperr.New(apperr.KindUnprocessable, currency.CodeUnsupportedCurrency, "bad code"), 422, "UNSUPPORTED_CURRENCY"},
		{apperr.New(apperr.KindUnavailable, currency.CodeRatesUnavailable, "down"), 503, "RATES_UNAVAILABLE"},
		{errors.New("secret internal detail"), 500, "INTERNAL"},
	} {
		h := currencyHandler(&fakeCurrencyService{err: c.err})
		for _, rec := range []*httptest.ResponseRecorder{
			postJSON(h, "/api/v1/convert", `{"amount":"1","from":"USD","to":"EUR"}`),
			do(h, http.MethodGet, "/api/v1/currencies", "", ""),
		} {
			body := rec.Body.String()
			if rec.Code != c.status || !strings.Contains(body, `"code":"`+c.code+`"`) {
				t.Errorf("%v: %d %s, want %d %s", c.err, rec.Code, body, c.status, c.code)
			}
			if strings.Contains(body, "secret internal detail") {
				t.Errorf("an unexpected error leaked: %s", body)
			}
		}
	}
}

func TestConvertRequestErrors(t *testing.T) {
	h := currencyHandler(&fakeCurrencyService{})
	cases := []struct {
		name, ctype, body string
		status            int
		code              string
	}{
		{"wrong content type", "text/plain", `{"amount":"1","from":"USD","to":"EUR"}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"no content type", "", `{"amount":"1","from":"USD","to":"EUR"}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"malformed json", "application/json", `{"amount":`, 400, "INVALID_REQUEST"},
		{"empty body", "application/json", ``, 400, "INVALID_REQUEST"},
		{"not an object", "application/json", `[1]`, 400, "INVALID_REQUEST"},
		{"trailing data", "application/json", `{"amount":"1","from":"USD","to":"EUR"} {}`, 400, "INVALID_REQUEST"},
		{"null amount", "application/json", `{"amount":null,"from":"USD","to":"EUR"}`, 400, "INVALID_REQUEST"},
		{"too large", "application/json", `{"amount":"` + strings.Repeat("9", MaxBodyBytes) + `","from":"USD","to":"EUR"}`, 413, "PAYLOAD_TOO_LARGE"},
	}
	for _, c := range cases {
		rec := do(h, http.MethodPost, "/api/v1/convert", c.ctype, c.body)
		if rec.Code != c.status || decodeErr(t, rec).Error.Code != c.code {
			t.Errorf("%s: %d %s, want %d %s", c.name, rec.Code, rec.Body.String(), c.status, c.code)
		}
	}
}

func TestCurrencyMethodsAreChecked(t *testing.T) {
	h := currencyHandler(&fakeCurrencyService{})
	rec := do(h, http.MethodGet, "/api/v1/convert", "", "")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST" {
		t.Errorf("GET /convert = %d Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
	rec = postJSON(h, "/api/v1/currencies", `{}`)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST /currencies = %d Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestCurrencyIsAStarterAndWarmsTheService(t *testing.T) {
	svc := &fakeCurrencyService{}
	var feature Feature = NewCurrency(svc)
	starter, ok := feature.(Starter)
	if !ok {
		t.Fatal("Currency must implement Starter")
	}
	starter.Start(context.Background())
	if svc.warmed != 1 {
		t.Errorf("warm-up ran %d times, want 1", svc.warmed)
	}
}

// The real service behind the real router: a provider failure is a clean 503
// that does not expose why.
func TestProviderFailureIsNotExposed(t *testing.T) {
	svc, provider, _ := currencyService(t, "fresh")
	provider.fail(errors.New("dial tcp 10.0.0.1:443: secret provider detail"))
	h := currencyHandler(svc)
	rec := postJSON(h, "/api/v1/convert", `{"amount":"1","from":"USD","to":"EUR"}`)
	if rec.Code != http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "secret") ||
		strings.Contains(rec.Body.String(), "dial") {
		t.Errorf("= %d %s", rec.Code, rec.Body.String())
	}
}
