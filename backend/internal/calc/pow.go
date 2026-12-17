package calc

import (
	"math"
	"math/big"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

const (
	// maxExactIntExponent bounds the integer exponent computed exactly.
	maxExactIntExponent = 1000
	// maxExactRationalDenominator and maxExactRationalNumerator bound the
	// rational exponent a/b for which exact roots are attempted.
	maxExactRationalDenominator = 64
	maxExactRationalNumerator   = 1000
	// maxExactPowerBits bounds the estimated size of an exact power so a base
	// whose numerator and denominator are both large cannot cost real time.
	maxExactPowerBits = 60000
)

// Pow returns x raised to y.
//
// Integer exponents of magnitude up to 1000 are exact (repeated squaring on
// rationals). A rational exponent a/b with b up to 64 and |a| up to 1000 takes
// exact integer roots of the numerator and denominator; if both are exact the
// result is exact (8^(1/3) = 2). Everything else uses float64. A negative base
// needs an exponent whose denominator is odd; otherwise it is a DOMAIN_ERROR.
// 0^0 is 1 and zero to a negative power is DIVISION_BY_ZERO.
func Pow(x, y Number) (Number, error) {
	xr, yr := x.rat(), y.rat()
	if yr.Sign() == 0 {
		return One(), nil
	}
	if xr.Sign() == 0 {
		if yr.Sign() < 0 {
			return Number{}, apperr.New(apperr.KindUnprocessable, apperr.CodeDivisionByZero,
				"Cannot raise zero to a negative power")
		}
		return Zero(), nil
	}
	if yr.IsInt() {
		return powInt(xr, yr.Num())
	}

	// Fractional exponent a/b in lowest terms with b > 1.
	a, b := yr.Num(), yr.Denom()
	negate := false
	base := xr
	if xr.Sign() < 0 {
		if b.Bit(0) == 0 {
			return Number{}, errDomain("A negative number has no real root of that kind")
		}
		negate = a.Bit(0) == 1 // odd numerator keeps the sign of the base
		base = new(big.Rat).Abs(xr)
	}

	res, err := powFractional(base, yr, a, b)
	if err != nil {
		return Number{}, err
	}
	if negate {
		return Neg(res), nil
	}
	return res, nil
}

func powFractional(base, y *big.Rat, a, b *big.Int) (Number, error) {
	if b.IsInt64() && b.Int64() <= maxExactRationalDenominator &&
		a.IsInt64() && abs64(a.Int64()) <= maxExactRationalNumerator {
		root, ok := exactRoot(base, int(b.Int64()))
		if ok {
			return powInt(root, a)
		}
	}
	return powReal(base, y)
}

// powReal returns base^y for base > 0 as exp(y ln base), formed from the exact
// operands (see bigmath.go). It serves every power that has no exact form, and
// keeps (1 + 1e-20)^1e20 at e instead of 1.
func powReal(base, y *big.Rat) (Number, error) {
	return expNumber(newFloat().Mul(lnRat(base), floatFromRat(y)))
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// powInt raises base (non-zero) to the integer k.
func powInt(base *big.Rat, k *big.Int) (Number, error) {
	if !k.IsInt64() || abs64(k.Int64()) > maxExactIntExponent {
		return powIntFloat(base, k)
	}
	e := k.Int64()
	absE := abs64(e)

	// Reject results outside the range before any big-number work.
	est := float64(e) * math.Log10(Number{r: new(big.Rat).Abs(base)}.float())
	if est >= 310 || est <= -310 {
		return Number{}, errOutOfRange()
	}
	if int64(base.Num().BitLen()+base.Denom().BitLen())*absE > maxExactPowerBits {
		return powIntFloat(base, k)
	}

	num := new(big.Int).Exp(base.Num(), big.NewInt(absE), nil)
	den := new(big.Int).Exp(base.Denom(), big.NewInt(absE), nil)
	if e < 0 {
		num, den = den, num
	}
	return fromRat(new(big.Rat).SetFrac(num, den))
}

// powIntFloat handles integer exponents too large for exact evaluation.
func powIntFloat(base *big.Rat, k *big.Int) (Number, error) {
	neg := base.Sign() < 0 && k.Bit(0) == 1
	res, err := powReal(new(big.Rat).Abs(base), new(big.Rat).SetInt(k))
	if err != nil {
		return Number{}, err
	}
	if neg {
		return Neg(res), nil
	}
	return res, nil
}

// Sqrt returns the square root. Perfect rational squares are exact.
func Sqrt(x Number) (Number, error) {
	if x.Sign() < 0 {
		return Number{}, errDomain("Square root is not defined for negative numbers")
	}
	if x.Sign() == 0 {
		return Zero(), nil
	}
	if root, ok := exactRoot(x.rat(), 2); ok {
		return fromRat(root)
	}
	return fromFloat(math.Sqrt(x.float()), true)
}

// Cbrt returns the real cube root. Perfect rational cubes are exact.
func Cbrt(x Number) (Number, error) {
	if x.Sign() == 0 {
		return Zero(), nil
	}
	abs := new(big.Rat).Abs(x.rat())
	var res Number
	if root, ok := exactRoot(abs, 3); ok {
		var err error
		if res, err = fromRat(root); err != nil {
			return Number{}, err
		}
	} else {
		var err error
		if res, err = fromFloat(math.Cbrt(Number{r: abs}.float()), true); err != nil {
			return Number{}, err
		}
	}
	if x.Sign() < 0 {
		return Neg(res), nil
	}
	return res, nil
}

// exactRoot returns the k-th root of the non-negative rational x when both the
// numerator and the denominator are perfect k-th powers.
func exactRoot(x *big.Rat, k int) (*big.Rat, bool) {
	n, ok := iroot(x.Num(), k)
	if !ok {
		return nil, false
	}
	d, ok := iroot(x.Denom(), k)
	if !ok {
		return nil, false
	}
	return new(big.Rat).SetFrac(n, d), true
}

// iroot returns floor(n^(1/k)) for n >= 0 and whether it is exact, using
// integer Newton iteration started above the root.
func iroot(n *big.Int, k int) (*big.Int, bool) {
	if n.Sign() == 0 || n.Cmp(big.NewInt(1)) == 0 {
		return new(big.Int).Set(n), true
	}
	if k == 2 {
		s := new(big.Int).Sqrt(n)
		return s, new(big.Int).Mul(s, s).Cmp(n) == 0
	}
	kk := big.NewInt(int64(k))
	km1 := big.NewInt(int64(k - 1))
	x := new(big.Int).Lsh(big.NewInt(1), uint((n.BitLen()+k-1)/k))
	for {
		xp := new(big.Int).Exp(x, km1, nil)
		y := new(big.Int).Quo(n, xp)
		y.Add(y, new(big.Int).Mul(km1, x))
		y.Quo(y, kk)
		if y.Cmp(x) >= 0 {
			break
		}
		x = y
	}
	return x, new(big.Int).Exp(x, kk, nil).Cmp(n) == 0
}
