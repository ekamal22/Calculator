package currency

import (
	"context"
	"testing"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

func convertOK(t *testing.T, s *Service, amount, from, to string) Conversion {
	t.Helper()
	c, err := s.Convert(context.Background(), amount, from, to)
	if err != nil {
		t.Fatalf("Convert(%q, %q, %q): %v", amount, from, to, err)
	}
	return c
}

// Every expected value was computed independently with exact rational and
// 90-digit decimal arithmetic (Python fractions and decimal), then rounded half
// away from zero.
func TestConvert(t *testing.T) {
	cases := []struct {
		name           string
		amount         string
		from, to       string
		rate, result   string
		wantAmountEcho string
	}{
		{"usd to eur", "250", "USD", "EUR", "0.93423", "233.56", "250"},
		{"eur to usd", "100", "EUR", "USD", "1.0704", "107.04", "100"},
		{"cross rate, zero decimals", "100", "USD", "JPY", "162.014", "16201", "100"},
		{"small rate", "5000", "JPY", "GBP", "0.0048371", "24.19", "5000"},
		{"lower case and spaces", " 250 ", "usd", " eur ", "0.93423", "233.56", "250"},
		{"leading point", ".5", "EUR", "USD", "1.0704", "0.54", ".5"},
		{"trailing point", "250.", "EUR", "EUR", "1", "250.00", "250."},
		{"zero", "0", "USD", "EUR", "0.93423", "0.00", "0"},
		{"zero in a zero-decimal currency", "0", "USD", "JPY", "162.014", "0", "0"},
		{"same currency rounds to minor units", "12.345678", "EUR", "EUR", "1", "12.35", "12.345678"},
		{"same currency, half away from zero", "12.5", "JPY", "JPY", "1", "13", "12.5"},
		{"three-decimal currency", "10", "EUR", "KWD", "0.33", "3.300", "10"},
		{"largest amount", "999999999999999", "EUR", "JPY", "173.42", "173419999999999827", "999999999999999"},
	}
	svc, _, _ := newTestService(t)
	for _, c := range cases {
		got := convertOK(t, svc, c.amount, c.from, c.to)
		if got.Rate != c.rate || got.Result != c.result || got.Amount != c.wantAmountEcho {
			t.Errorf("%s: rate %q result %q amount %q, want %q %q %q",
				c.name, got.Rate, got.Result, got.Amount, c.rate, c.result, c.wantAmountEcho)
		}
		if got.From != trimUpper(c.from) || got.To != trimUpper(c.to) {
			t.Errorf("%s: codes %s to %s", c.name, got.From, got.To)
		}
		if got.RateDate != "2026-12-16" || !got.FetchedAt.Equal(t0) || got.Stale {
			t.Errorf("%s: dates %q %v stale=%v", c.name, got.RateDate, got.FetchedAt, got.Stale)
		}
	}
}

func trimUpper(s string) string {
	for len(s) > 0 && s[0] == ' ' {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] == ' ' {
		s = s[:len(s)-1]
	}
	out := []byte(s)
	for i, b := range out {
		if b >= 'a' && b <= 'z' {
			out[i] = b - 32
		}
	}
	return string(out)
}

// Rounding a six-decimal string a second time can disagree with rounding the
// exact value once. These amounts (found by exact search) convert to values just
// below a half cent: 0.004671 EUR is 0.0049998... USD, which is 0.00 to the cent,
// but its six-decimal form 0.005000 would be rounded up to 0.01.
func TestConvertRoundsOnceFromTheExactValue(t *testing.T) {
	svc, _, _ := newTestService(t)
	for _, c := range []struct{ amount, result string }{
		{"0.004671", "0.00"}, // exact 0.004999838...
		{"0.014013", "0.01"}, // exact 0.014999669...
		{"0.032698", "0.03"}, // exact 0.034999939...
		{"0.005", "0.01"},    // exact 0.005352, rounds up
	} {
		if got := convertOK(t, svc, c.amount, "EUR", "USD").Result; got != c.result {
			t.Errorf("%s EUR in USD = %q, want %q", c.amount, got, c.result)
		}
	}
	// The same-currency path rounds once too: half goes away from zero.
	if got := convertOK(t, svc, "0.5", "JPY", "JPY").Result; got != "1" {
		t.Errorf("0.5 JPY = %q, want 1", got)
	}
	if got := convertOK(t, svc, "0.499999", "JPY", "JPY").Result; got != "0" {
		t.Errorf("0.499999 JPY = %q, want 0", got)
	}
}

func TestConvertReportsStaleness(t *testing.T) {
	svc, p, clock := newTestService(t)
	convertOK(t, svc, "1", "USD", "EUR")
	clock.Advance(3 * time.Hour)
	p.SetError(errProviderDown)
	got := convertOK(t, svc, "1", "USD", "EUR")
	if !got.Stale || !got.FetchedAt.Equal(t0) || got.RateDate != "2026-12-16" {
		t.Errorf("stale conversion = %+v", got)
	}
}

func TestConvertErrors(t *testing.T) {
	svc, p, _ := newTestService(t)
	cases := []struct {
		name         string
		amount       string
		from, to     string
		code, msg    string
		kind         apperr.Kind
		wantProvider int // provider calls made by this case
	}{
		{"empty amount", "", "USD", "EUR", CodeInvalidAmount, msgAmountEmpty, apperr.KindInvalidInput, 0},
		{"negative amount", "-1", "USD", "EUR", CodeInvalidAmount, msgAmountNegative, apperr.KindInvalidInput, 0},
		{"malformed from", "1", "US", "EUR", CodeUnsupportedCurrency, "Currency code must be three letters", apperr.KindUnprocessable, 0},
		{"malformed to", "1", "USD", "EU1", CodeUnsupportedCurrency, "Currency code must be three letters", apperr.KindUnprocessable, 0},
		{"empty code", "1", "", "EUR", CodeUnsupportedCurrency, "Currency code must be three letters", apperr.KindUnprocessable, 0},
		{"non-ASCII code", "1", "ÉUR", "USD", CodeUnsupportedCurrency, "Currency code must be three letters", apperr.KindUnprocessable, 0},
		{"unknown from", "1", "XYZ", "EUR", CodeUnsupportedCurrency, "XYZ is not a supported currency", apperr.KindUnprocessable, 1},
		{"unknown to", "1", "EUR", "abc", CodeUnsupportedCurrency, "ABC is not a supported currency", apperr.KindUnprocessable, 0},
	}
	for _, c := range cases {
		before := p.Calls()
		_, err := svc.Convert(context.Background(), c.amount, c.from, c.to)
		e, ok := apperr.As(err)
		if !ok || e.Code != c.code || e.Message != c.msg || e.Kind != c.kind {
			t.Errorf("%s: %v, want %s %q", c.name, err, c.code, c.msg)
		}
		if got := p.Calls() - before; got != c.wantProvider {
			t.Errorf("%s: provider calls = %d, want %d", c.name, got, c.wantProvider)
		}
	}
}

func TestConvertWithoutRates(t *testing.T) {
	svc, p, _ := newTestService(t)
	p.SetError(errProviderDown)
	_, err := svc.Convert(context.Background(), "1", "USD", "EUR")
	wantUnavailable(t, err)
	// A bad request is still reported as such while the provider is down.
	_, err = svc.Convert(context.Background(), "x", "USD", "EUR")
	if e, ok := apperr.As(err); !ok || e.Code != CodeInvalidAmount {
		t.Errorf("bad amount while down = %v", err)
	}
}

func TestCurrencies(t *testing.T) {
	svc, p, clock := newTestService(t)
	list, err := svc.Currencies(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Currencies) != 5 || list.Currencies[0].Code != "EUR" || list.Currencies[4].Code != "USD" ||
		list.RateDate != "2026-12-16" || list.Stale {
		t.Errorf("list = %+v", list)
	}

	clock.Advance(2 * time.Hour)
	p.SetError(errProviderDown)
	list, err = svc.Currencies(context.Background())
	if err != nil || !list.Stale {
		t.Errorf("stale list = %+v, %v", list, err)
	}

	cold, cp, _ := newTestService(t)
	cp.SetError(errProviderDown)
	_, err = cold.Currencies(context.Background())
	wantUnavailable(t, err)
}

func TestServiceWarm(t *testing.T) {
	svc, p, _ := newTestService(t)
	svc.Warm(context.Background())
	if p.Calls() != 1 {
		t.Errorf("warm-up made %d provider calls, want 1", p.Calls())
	}
	convertOK(t, svc, "1", "USD", "EUR")
	if p.Calls() != 1 {
		t.Errorf("the first request after warm-up fetched again: %d calls", p.Calls())
	}
}

func TestMinorUnits(t *testing.T) {
	for code, want := range map[string]int{
		"USD": 2, "EUR": 2, "GBP": 2, "HUF": 2, "IDR": 2,
		"JPY": 0, "KRW": 0, "ISK": 0, "VND": 0,
		"KWD": 3, "BHD": 3,
	} {
		if got := minorUnits(code); got != want {
			t.Errorf("minorUnits(%s) = %d, want %d", code, got, want)
		}
	}
}
