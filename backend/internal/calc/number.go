// Package calc is the numeric core: an exact rational Number, its parsing and
// display, the arithmetic primitives and the mathematical functions.
//
// Values are exact rationals. Functions whose results are not rational are
// computed in float64 and bridged back as the shortest round-trip decimal.
// There is no tolerance-based snapping anywhere: exactness comes from exact
// algorithms (integer arithmetic, exact roots, verified logarithms and exact
// angle reduction), never from deciding that a result is "close enough".
package calc

import (
	"math/big"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// Limits of the precision policy (PRD section 8.1 and ARCHITECTURE 4.2).
const (
	// MaxBits is the largest numerator or denominator, in bits, kept exactly.
	MaxBits = 512
	// GuardDigits is the number of significant digits a guarded value keeps.
	GuardDigits = 34
	// DisplayDigits is the number of significant digits shown to people.
	DisplayDigits = 15
	// MaxTokenLength is the longest numeric string the service accepts.
	MaxTokenLength = 400
)

var (
	// rangeMin and rangeMax bound the magnitude of any non-zero value.
	rangeMin = new(big.Rat).SetFrac(big.NewInt(1), pow10(308))
	rangeMax = new(big.Rat).SetInt(pow10(308))
)

// Number is an immutable exact rational. The zero value is the number 0.
type Number struct {
	r *big.Rat
}

// rat returns the underlying rational. Callers must not modify it.
func (n Number) rat() *big.Rat {
	if n.r == nil {
		return new(big.Rat)
	}
	return n.r
}

// Zero returns 0.
func Zero() Number { return Number{} }

// One returns 1.
func One() Number { return Number{r: big.NewRat(1, 1)} }

// FromInt returns the number with the given integer value.
func FromInt(v int64) Number { return Number{r: big.NewRat(v, 1)} }

// FromFrac returns num/den. The denominator must not be zero.
func FromFrac(num, den int64) Number { return Number{r: big.NewRat(num, den)} }

// Sign returns -1, 0 or +1.
func (n Number) Sign() int { return n.rat().Sign() }

// IsInt reports whether the value is a whole number.
func (n Number) IsInt() bool { return n.rat().IsInt() }

// Cmp compares two numbers and returns -1, 0 or +1.
func (n Number) Cmp(m Number) int { return n.rat().Cmp(m.rat()) }

// Equal reports whether two numbers have the same value.
func (n Number) Equal(m Number) bool { return n.Cmp(m) == 0 }

// BitLen returns the larger of the numerator and denominator sizes in bits.
func (n Number) BitLen() int {
	r := n.rat()
	return max(r.Num().BitLen(), r.Denom().BitLen())
}

// Token returns the exact wire form of the value: "n" for integers and "n/d"
// in lowest terms otherwise. Parse accepts every token Token produces.
func (n Number) Token() string {
	r := n.rat()
	if r.IsInt() {
		return r.Num().String()
	}
	return r.Num().String() + "/" + r.Denom().String()
}

// String implements fmt.Stringer using the exact token.
func (n Number) String() string { return n.Token() }

// fromRat applies the precision guard and the range check to a freshly
// computed rational. The caller must not retain r.
func fromRat(r *big.Rat) (Number, error) {
	if r.Num().BitLen() > MaxBits || r.Denom().BitLen() > MaxBits {
		r = roundSignificant(r, GuardDigits)
	}
	if r.Sign() != 0 {
		abs := new(big.Rat).Abs(r)
		if abs.Cmp(rangeMin) < 0 || abs.Cmp(rangeMax) >= 0 {
			return Number{}, errOutOfRange()
		}
	}
	return Number{r: r}, nil
}

func errOutOfRange() *apperr.Error {
	return apperr.New(apperr.KindUnprocessable, apperr.CodeOutOfRange,
		"Result is too large or too small to represent")
}

func errDivisionByZero() *apperr.Error {
	return apperr.New(apperr.KindUnprocessable, apperr.CodeDivisionByZero, "Cannot divide by zero")
}

func errDomain(message string) *apperr.Error {
	return apperr.New(apperr.KindUnprocessable, apperr.CodeDomainError, message)
}

func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// decimalExponent returns e such that 10^e <= abs < 10^(e+1). abs must be
// positive.
func decimalExponent(abs *big.Rat) int {
	// The bit lengths bracket log10 to within one unit; two comparisons settle it.
	diff := abs.Num().BitLen() - abs.Denom().BitLen()
	e := int(float64(diff) * 0.30102999566398120)
	for abs.Cmp(pow10Rat(e)) < 0 {
		e--
	}
	for abs.Cmp(pow10Rat(e+1)) >= 0 {
		e++
	}
	return e
}

func pow10Rat(e int) *big.Rat {
	if e >= 0 {
		return new(big.Rat).SetInt(pow10(e))
	}
	return new(big.Rat).SetFrac(big.NewInt(1), pow10(-e))
}

// roundDigits rounds abs (positive) half away from zero to the given number
// of significant digits. It returns the digit integer m, with exactly
// `digits` digits, and the decimal exponent e of the leading digit, so that
// abs is approximately m * 10^(e-digits+1).
func roundDigits(abs *big.Rat, digits int) (*big.Int, int) {
	e := decimalExponent(abs)
	shift := digits - 1 - e // abs * 10^shift has `digits` integer digits
	scaled := new(big.Rat).Set(abs)
	if shift >= 0 {
		scaled.Mul(scaled, new(big.Rat).SetInt(pow10(shift)))
	} else {
		scaled.Quo(scaled, new(big.Rat).SetInt(pow10(-shift)))
	}
	// floor(scaled + 1/2) is round-half-up, which is half away for positives.
	scaled.Add(scaled, big.NewRat(1, 2))
	m := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	if m.Cmp(pow10(digits)) >= 0 { // 9.99... rounded up to 10.00...
		m = pow10(digits - 1)
		e++
	}
	return m, e
}

// roundSignificant returns r rounded half away from zero to the given number
// of significant digits.
func roundSignificant(r *big.Rat, digits int) *big.Rat {
	if r.Sign() == 0 {
		return new(big.Rat)
	}
	abs := new(big.Rat).Abs(r)
	m, e := roundDigits(abs, digits)
	out := new(big.Rat).SetInt(m)
	if k := e - digits + 1; k >= 0 {
		out.Mul(out, new(big.Rat).SetInt(pow10(k)))
	} else {
		out.Quo(out, new(big.Rat).SetInt(pow10(-k)))
	}
	if r.Sign() < 0 {
		out.Neg(out)
	}
	return out
}
