package calc

import (
	"math/big"
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// maxExponent bounds the decimal exponent of a numeric string (400)
// before any big-number work, so "1e999999999" can never allocate.
const maxExponent = 400

// Parse reads a numeric operand: a decimal
// [+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)? or an exact fraction [+-]?\d+/\d+
// with a non-zero denominator. The string is limited to 400 characters and a
// decimal exponent to 400 in magnitude. NaN, Infinity, hexadecimal, underscores
// and surrounding spaces are rejected. The value goes through the precision
// guard and the range check, so Parse(Token(x)) equals x for every x the
// service can produce.
//
// Every failure is INVALID_OPERAND.
func Parse(s string) (Number, error) {
	r, why := parseRat(s)
	if why != "" {
		return Number{}, apperr.New(apperr.KindInvalidInput, apperr.CodeInvalidOperand, why)
	}
	n, err := fromRat(r)
	if err != nil {
		return Number{}, apperr.New(apperr.KindInvalidInput, apperr.CodeInvalidOperand,
			"Number is outside the supported range")
	}
	return n, nil
}

// ParseLiteral reads a decimal literal that the expression lexer has already
// shaped as digits, an optional fraction and an optional exponent. Magnitudes
// outside the supported range are OUT_OF_RANGE rather than INVALID_OPERAND.
func ParseLiteral(s string) (Number, error) {
	r, why := parseRat(s)
	if why != "" {
		return Number{}, apperr.New(apperr.KindUnprocessable, apperr.CodeOutOfRange, why)
	}
	return fromRat(r)
}

// parseRat returns the rational for s, or a reason it is not acceptable.
func parseRat(s string) (*big.Rat, string) {
	const invalid = "Not a valid number"
	if s == "" {
		return nil, "A number is required"
	}
	if len(s) > MaxTokenLength {
		return nil, "Number is too long"
	}
	if i := strings.IndexByte(s, '/'); i >= 0 {
		return parseFraction(s[:i], s[i+1:])
	}
	return parseDecimal(s, invalid)
}

func parseFraction(numS, denS string) (*big.Rat, string) {
	const invalid = "Not a valid fraction"
	num, ok := parseSignedDigits(numS)
	if !ok {
		return nil, invalid
	}
	if denS == "" || !allDigits(denS) {
		return nil, invalid
	}
	den, ok := new(big.Int).SetString(denS, 10)
	if !ok {
		return nil, invalid
	}
	if den.Sign() == 0 {
		return nil, "Fraction denominator cannot be zero"
	}
	return new(big.Rat).SetFrac(num, den), ""
}

func parseSignedDigits(s string) (*big.Int, bool) {
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" || !allDigits(s) {
		return nil, false
	}
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, false
	}
	if neg {
		v.Neg(v)
	}
	return v, true
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseDecimal(s, invalid string) (*big.Rat, string) {
	i := 0
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	intStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	intDigits := s[intStart:i]
	fracDigits := ""
	if i < len(s) && s[i] == '.' {
		i++
		fracStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		fracDigits = s[fracStart:i]
	}
	if intDigits == "" && fracDigits == "" {
		return nil, invalid
	}
	exp := 0
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			expNeg = s[i] == '-'
			i++
		}
		expStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		expDigits := strings.TrimLeft(s[expStart:i], "0")
		if expStart == i {
			return nil, invalid
		}
		if len(expDigits) > 3 {
			return nil, "Exponent is too large"
		}
		for _, c := range expDigits {
			exp = exp*10 + int(c-'0')
		}
		if exp > maxExponent {
			return nil, "Exponent is too large"
		}
		if expNeg {
			exp = -exp
		}
	}
	if i != len(s) {
		return nil, invalid
	}

	mant, ok := new(big.Int).SetString(intDigits+fracDigits, 10)
	if !ok {
		return nil, invalid
	}
	scale := exp - len(fracDigits)
	r := new(big.Rat).SetInt(mant)
	switch {
	case scale > 0:
		r.Mul(r, new(big.Rat).SetInt(pow10(scale)))
	case scale < 0:
		r.Quo(r, new(big.Rat).SetInt(pow10(-scale)))
	}
	if neg {
		r.Neg(r)
	}
	return r, ""
}
