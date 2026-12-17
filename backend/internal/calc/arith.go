package calc

import (
	"math"
	"math/big"
	"strconv"
)

// Add returns a + b.
func Add(a, b Number) (Number, error) {
	return fromRat(new(big.Rat).Add(a.rat(), b.rat()))
}

// Sub returns a - b.
func Sub(a, b Number) (Number, error) {
	return fromRat(new(big.Rat).Sub(a.rat(), b.rat()))
}

// Mul returns a * b.
func Mul(a, b Number) (Number, error) {
	return fromRat(new(big.Rat).Mul(a.rat(), b.rat()))
}

// Div returns a / b. A zero divisor is DIVISION_BY_ZERO.
func Div(a, b Number) (Number, error) {
	if b.Sign() == 0 {
		return Number{}, errDivisionByZero()
	}
	return fromRat(new(big.Rat).Quo(a.rat(), b.rat()))
}

// Neg returns -a.
func Neg(a Number) Number {
	return Number{r: new(big.Rat).Neg(a.rat())}
}

// Abs returns |a|.
func Abs(a Number) Number {
	return Number{r: new(big.Rat).Abs(a.rat())}
}

// float returns the nearest float64 of the value. Values are range-checked, so
// the result is finite.
func (n Number) float() float64 {
	f, _ := n.rat().Float64()
	return f
}

// fromFloat bridges a float64 result back into an exact Number: the shortest
// decimal that round-trips the float64 (at most 17 significant digits), taken
// as an exact rational. A NaN is a DOMAIN_ERROR. Infinity is OUT_OF_RANGE, and
// so is zero when nonZero is set (the true result is not zero, so zero means
// the float64 underflowed).
func fromFloat(f float64, nonZero bool) (Number, error) {
	switch {
	case math.IsNaN(f):
		return Number{}, errDomain("Result is not a real number")
	case math.IsInf(f, 0):
		return Number{}, errOutOfRange()
	case f == 0:
		if nonZero {
			return Number{}, errOutOfRange()
		}
		return Zero(), nil
	}
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'e', -1, 64))
	if !ok {
		return Number{}, errDomain("Result is not a real number")
	}
	return fromRat(r)
}
