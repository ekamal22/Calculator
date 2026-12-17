package currency

import (
	"regexp"
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// The amount policy (PRD 8.1, ARCHITECTURE 4.5, decision D44) is one rule that
// the service and the form both enforce:
//
//   - surrounding ASCII spaces and tabs are removed first;
//   - what remains is 1 to 15 digits with an optional decimal point and up to 6
//     decimals ("250", "250.", "12.5"), or a decimal point followed by 1 to 6
//     digits (".5");
//   - no sign, exponent, thousands separator, fraction token or inner space.
const (
	maxIntegerDigits  = 15
	maxFractionDigits = 6
)

var amountPattern = regexp.MustCompile(`^(?:[0-9]{1,15}(?:\.[0-9]{0,6})?|\.[0-9]{1,6})$`)

// The wording is mirrored by the form (frontend modes/currency/amount.ts) and
// pinned by the shared contract fixture, so the two cannot drift apart.
const (
	msgAmountEmpty    = "Enter an amount"
	msgAmountNegative = "Amount cannot be negative"
	msgAmountDigits   = "Use at most 15 digits before the decimal point"
	msgAmountDecimals = "Use at most 6 decimal places"
	msgAmountFormat   = "Enter a plain number such as 250 or 12.5"
)

// Amount is a validated amount: its text as echoed to the client (trimmed) and
// its exact value.
type Amount struct {
	Text  string
	Value calc.Number
}

// ParseAmount applies the amount policy. Every failure is INVALID_AMOUNT with a
// message that says what to change.
func ParseAmount(input string) (Amount, error) {
	text := strings.Trim(input, " \t")
	if !amountPattern.MatchString(text) {
		return Amount{}, invalidAmount(amountProblem(text))
	}
	value, err := calc.Parse(text)
	if err != nil {
		return Amount{}, err
	}
	return Amount{Text: text, Value: value}, nil
}

// amountProblem explains why text, which already failed the pattern, is not an
// amount. It only chooses the message; acceptance is decided by the pattern.
func amountProblem(text string) string {
	if text == "" {
		return msgAmountEmpty
	}
	if strings.HasPrefix(text, "-") {
		return msgAmountNegative
	}
	whole, fraction, _ := strings.Cut(text, ".")
	if isDigits(whole) && isDigits(fraction) && (whole != "" || fraction != "") {
		if len(whole) > maxIntegerDigits {
			return msgAmountDigits
		}
		if len(fraction) > maxFractionDigits {
			return msgAmountDecimals
		}
	}
	return msgAmountFormat
}

// isDigits reports whether s has only ASCII digits (the empty string passes).
func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
