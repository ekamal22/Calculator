package currency

import (
	"context"
	"strings"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// Service is what the HTTP layer uses: the currency list and conversions.
type Service struct {
	source *Source
}

// NewService returns a Service backed by source.
func NewService(source *Source) *Service { return &Service{source: source} }

// CurrencyList is the supported currencies with the freshness of the rates they
// come from.
type CurrencyList struct {
	Currencies []Currency
	RateDate   string
	Stale      bool
}

// Conversion is the outcome of one conversion. Amount is the validated amount as
// echoed to the client. Result is in the target currency's minor units and Rate
// is the unit rate to 6 significant digits. RateDate is when the ECB published
// the rates and FetchedAt when this service retrieved them.
type Conversion struct {
	Amount    string
	From      string
	To        string
	Rate      string
	Result    string
	RateDate  string
	FetchedAt time.Time
	Stale     bool
}

// Warm fetches the rates once, ignoring failure (the refresh logs it).
func (s *Service) Warm(ctx context.Context) { s.source.Warm(ctx) }

// Currencies lists the supported currencies, sorted by code.
func (s *Service) Currencies(ctx context.Context) (CurrencyList, error) {
	snap, stale, err := s.source.Get(ctx)
	if err != nil {
		return CurrencyList{}, err
	}
	return CurrencyList{Currencies: snap.Currencies(), RateDate: snap.RateDate, Stale: stale}, nil
}

// Convert converts amount from one currency to another. Request problems are
// reported before the provider is consulted: a bad amount (INVALID_AMOUNT), then
// a malformed currency code (UNSUPPORTED_CURRENCY). Only then are rates needed,
// and a code the snapshot does not list is UNSUPPORTED_CURRENCY too.
func (s *Service) Convert(ctx context.Context, amount, from, to string) (Conversion, error) {
	parsed, err := ParseAmount(amount)
	if err != nil {
		return Conversion{}, err
	}
	from, err = normalizeCode(from)
	if err != nil {
		return Conversion{}, err
	}
	to, err = normalizeCode(to)
	if err != nil {
		return Conversion{}, err
	}
	snap, stale, err := s.source.Get(ctx)
	if err != nil {
		return Conversion{}, err
	}
	conversion, err := convert(snap, parsed, from, to)
	if err != nil {
		return Conversion{}, err
	}
	conversion.Stale = stale
	return conversion, nil
}

// normalizeCode trims and upper-cases a currency code and checks its shape. The
// input is never echoed back beyond the three letters that passed.
func normalizeCode(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !codePattern.MatchString(code) {
		return "", unsupportedCurrency("Currency code must be three letters")
	}
	return code, nil
}

// convert is the arithmetic: an exact cross rate through the euro, an exact
// product, and one rounding of the result to the target's minor units (D43).
func convert(snap Snapshot, amount Amount, from, to string) (Conversion, error) {
	for _, code := range []string{from, to} {
		if !snap.Has(code) {
			return Conversion{}, unsupportedCurrency(code + " is not a supported currency")
		}
	}
	rate := calc.One()
	if from != to {
		var err error
		rate, err = calc.Div(snap.rates[to], snap.rates[from])
		if err != nil {
			return Conversion{}, err
		}
	}
	result, err := calc.Mul(amount.Value, rate)
	if err != nil {
		return Conversion{}, err
	}
	return Conversion{
		Amount:    amount.Text,
		From:      from,
		To:        to,
		Rate:      rate.SignificantString(6),
		Result:    result.FixedString(minorUnits(to)),
		RateDate:  snap.RateDate,
		FetchedAt: snap.FetchedAt,
	}, nil
}
