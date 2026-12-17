package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/currency"
)

// CurrencyService is what the currency endpoints need from the currency
// package. Tests inject a fake.
type CurrencyService interface {
	Currencies(ctx context.Context) (currency.CurrencyList, error)
	Convert(ctx context.Context, amount, from, to string) (currency.Conversion, error)
	Warm(ctx context.Context)
}

// Currency is the Currency mode endpoint group: GET /currencies and
// POST /convert. It translates between HTTP and the currency package and holds
// no conversion logic.
type Currency struct {
	svc CurrencyService
}

// NewCurrency returns the endpoint group backed by svc.
func NewCurrency(svc CurrencyService) Currency { return Currency{svc: svc} }

type currenciesResponse struct {
	Currencies []currencyEntry `json:"currencies"`
	RateDate   string          `json:"rateDate"`
	Stale      bool            `json:"stale"`
	Source     string          `json:"source"`
}

type currencyEntry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type convertRequest struct {
	Amount *NumberInput `json:"amount"`
	From   *string      `json:"from"`
	To     *string      `json:"to"`
}

type convertResponse struct {
	Amount    string `json:"amount"`
	From      string `json:"from"`
	To        string `json:"to"`
	Rate      string `json:"rate"`
	Result    string `json:"result"`
	RateDate  string `json:"rateDate"`
	FetchedAt string `json:"fetchedAt"`
	Stale     bool   `json:"stale"`
	Source    string `json:"source"`
}

// Register implements Feature.
func (c Currency) Register(r *Router) {
	r.Handle(http.MethodGet, "/currencies", c.currencies)
	r.Handle(http.MethodPost, "/convert", c.convert)
}

// Start implements Starter: it warms the rate cache once the server is
// listening. A failure is logged by the cache and otherwise ignored.
func (c Currency) Start(ctx context.Context) { c.svc.Warm(ctx) }

func (c Currency) currencies(w http.ResponseWriter, r *http.Request) error {
	list, err := c.svc.Currencies(r.Context())
	if err != nil {
		return err
	}
	entries := make([]currencyEntry, len(list.Currencies))
	for i, cur := range list.Currencies {
		entries[i] = currencyEntry{Code: cur.Code, Name: cur.Name}
	}
	writeJSON(w, http.StatusOK, currenciesResponse{
		Currencies: entries,
		RateDate:   list.RateDate,
		Stale:      list.Stale,
		Source:     currency.SourceName,
	})
	return nil
}

func (c Currency) convert(w http.ResponseWriter, r *http.Request) error {
	var req convertRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		return err
	}
	switch {
	case req.Amount == nil:
		return invalidRequest("Field \"amount\" is required")
	case req.From == nil:
		return invalidRequest("Field \"from\" is required")
	case req.To == nil:
		return invalidRequest("Field \"to\" is required")
	}

	got, err := c.svc.Convert(r.Context(), req.Amount.String(), *req.From, *req.To)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, convertResponse{
		Amount:    got.Amount,
		From:      got.From,
		To:        got.To,
		Rate:      got.Rate,
		Result:    got.Result,
		RateDate:  got.RateDate,
		FetchedAt: got.FetchedAt.UTC().Format(time.RFC3339),
		Stale:     got.Stale,
		Source:    currency.SourceName,
	})
	return nil
}
