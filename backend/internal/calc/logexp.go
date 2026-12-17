package calc

import (
	"math"
	"math/big"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// maxLogExponent bounds the integer k tried when checking for an exact
// logarithm. log2 of the largest representable value is below 1024.
const maxLogExponent = 1100

// Exp returns e^x. Only x = 0 has a rational result. A magnitude above about
// 709 is OUT_OF_RANGE.
func Exp(x Number) (Number, error) {
	if x.Sign() == 0 {
		return One(), nil
	}
	return expNumber(floatFromRat(x.rat()))
}

// Ln returns the natural logarithm. It needs x > 0; ln(1) = 0 is the only
// rational value.
func Ln(x Number) (Number, error) {
	if x.Sign() <= 0 {
		return Number{}, errDomain("Logarithm argument must be positive")
	}
	if x.Equal(One()) {
		return Zero(), nil
	}
	return fromBig(lnRat(x.rat()), false)
}

// Log returns the logarithm of x in the given base. It needs x > 0, base > 0
// and base != 1.
//
// The result is exact when it is an integer k with base^k = x. A float64
// quotient only proposes the candidate k; the claim is then verified in exact
// rational arithmetic, so a near miss can never be mistaken for an integer.
func Log(x, base Number) (Number, error) {
	if base.Sign() <= 0 || base.Equal(One()) {
		return Number{}, errDomain("Logarithm base must be positive and not 1")
	}
	if x.Sign() <= 0 {
		return Number{}, errDomain("Logarithm argument must be positive")
	}

	// Both logarithms come from the exact operands (see bigmath.go), so a base
	// or an argument a hair away from 1 keeps its digits.
	quotientBig := newFloat().Quo(lnRat(x.rat()), lnRat(base.rat()))
	quotient, _ := quotientBig.Float64()
	if k := math.Round(quotient); math.Abs(quotient-k) < 1e-9 && math.Abs(k) <= maxLogExponent {
		if exactPowerEquals(base.rat(), int64(k), x.rat()) {
			return FromInt(int64(k)), nil
		}
	}
	return fromBig(quotientBig, false)
}

// Log2 returns the base-2 logarithm.
func Log2(x Number) (Number, error) { return Log(x, FromInt(2)) }

// Log10 returns the base-10 logarithm.
func Log10(x Number) (Number, error) { return Log(x, FromInt(10)) }

// exactPowerEquals reports whether base^k == target in exact arithmetic. It
// gives up (false) when the power would be too large to be worth computing.
func exactPowerEquals(base *big.Rat, k int64, target *big.Rat) bool {
	absK := abs64(k)
	if int64(base.Num().BitLen()+base.Denom().BitLen())*absK > maxExactPowerBits {
		return false
	}
	num := new(big.Int).Exp(base.Num(), big.NewInt(absK), nil)
	den := new(big.Int).Exp(base.Denom(), big.NewInt(absK), nil)
	if k < 0 {
		num, den = den, num
	}
	return num.Cmp(target.Num()) == 0 && den.Cmp(target.Denom()) == 0
}

// Factorial returns n! for an integer n from 0 to 170. A negative or
// non-integer argument is a DOMAIN_ERROR; an argument above 170 is
// OUT_OF_RANGE because the result exceeds the supported magnitude.
func Factorial(n Number) (Number, error) {
	if !n.IsInt() || n.Sign() < 0 {
		return Number{}, apperr.New(apperr.KindUnprocessable, apperr.CodeDomainError,
			"Factorial needs a whole number from 0 to 170")
	}
	if n.rat().Num().Cmp(big.NewInt(170)) > 0 {
		return Number{}, errOutOfRange()
	}
	result := big.NewInt(1)
	for i := int64(2); i <= n.rat().Num().Int64(); i++ {
		result.Mul(result, big.NewInt(i))
	}
	return fromRat(new(big.Rat).SetInt(result))
}
