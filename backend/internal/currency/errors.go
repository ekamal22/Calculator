package currency

import "github.com/ekamal22/Calculator/backend/internal/apperr"

// Error codes owned by Currency mode. They are created with apperr.New and are
// not listed in package apperr, so a feature never edits the shared constants.
const (
	// CodeInvalidAmount is an amount that breaks the amount policy (400).
	CodeInvalidAmount = "INVALID_AMOUNT"
	// CodeUnsupportedCurrency is a code that is malformed or that the rate
	// provider does not list (422).
	CodeUnsupportedCurrency = "UNSUPPORTED_CURRENCY"
	// CodeRatesUnavailable means no usable rates exist: the provider failed and
	// there is no snapshot young enough to serve (503).
	CodeRatesUnavailable = "RATES_UNAVAILABLE"
)

func invalidAmount(message string) *apperr.Error {
	return apperr.New(apperr.KindInvalidInput, CodeInvalidAmount, message)
}

func unsupportedCurrency(message string) *apperr.Error {
	return apperr.New(apperr.KindUnprocessable, CodeUnsupportedCurrency, message)
}

func ratesUnavailable() *apperr.Error {
	return apperr.New(apperr.KindUnavailable, CodeRatesUnavailable,
		"Exchange rates are unavailable right now. Try again.")
}
