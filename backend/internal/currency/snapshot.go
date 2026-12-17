package currency

import (
	"sort"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// SourceName is how every response names where the rates come from.
const SourceName = "European Central Bank via Frankfurter"

// baseCurrency is the currency the provider quotes everything against.
const baseCurrency = "EUR"

// Quote is what a provider returns: the publication date of the rates, the
// units of each currency per one euro (the euro itself is not listed) and,
// when the provider offers them, display names.
type Quote struct {
	Date  string
	Rates map[string]calc.Number
	Names map[string]string
}

// Snapshot is a validated Quote stamped with the time the service fetched it.
// It is immutable after construction, so it is safe to share between requests.
type Snapshot struct {
	// RateDate is the date the ECB published the rates (the provider's date).
	RateDate string
	// FetchedAt is when this service retrieved them. The two are different
	// facts: over a weekend RateDate is days older than FetchedAt.
	FetchedAt time.Time

	rates map[string]calc.Number // units per one euro, euro included
	names map[string]string
}

func newSnapshot(q Quote, fetchedAt time.Time) Snapshot {
	rates := make(map[string]calc.Number, len(q.Rates)+1)
	for code, rate := range q.Rates {
		rates[code] = rate
	}
	rates[baseCurrency] = calc.One()
	names := make(map[string]string, len(q.Names))
	for code, name := range q.Names {
		names[code] = name
	}
	return Snapshot{RateDate: q.Date, FetchedAt: fetchedAt, rates: rates, names: names}
}

// Currency is a code with its display name.
type Currency struct {
	Code string
	Name string
}

// Currencies lists the supported currencies sorted by code. A code without a
// provider name is listed under its own code.
func (s Snapshot) Currencies() []Currency {
	list := make([]Currency, 0, len(s.rates))
	for code := range s.rates {
		name := s.names[code]
		if name == "" {
			name = code
		}
		list = append(list, Currency{Code: code, Name: name})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Code < list[j].Code })
	return list
}

// Has reports whether the snapshot lists the currency.
func (s Snapshot) Has(code string) bool {
	_, ok := s.rates[code]
	return ok
}

// minorUnitDigits is how many decimals the currency's smallest unit has
// (ISO 4217). Most currencies have 2; the entries below are the exceptions.
// Only JPY, KRW and ISK occur in the provider's list today. The list of
// supported currencies itself is never hard-coded; only this formatting fact is.
var minorUnitDigits = map[string]int{
	// zero decimals
	"BIF": 0, "CLP": 0, "DJF": 0, "GNF": 0, "ISK": 0, "JPY": 0, "KMF": 0, "KRW": 0,
	"PYG": 0, "RWF": 0, "UGX": 0, "UYI": 0, "VND": 0, "VUV": 0, "XAF": 0, "XOF": 0, "XPF": 0,
	// three decimals
	"BHD": 3, "IQD": 3, "JOD": 3, "KWD": 3, "LYD": 3, "OMR": 3, "TND": 3,
}

func minorUnits(code string) int {
	if digits, ok := minorUnitDigits[code]; ok {
		return digits
	}
	return 2
}
