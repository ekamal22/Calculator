package calc

import (
	"math"
	"math/big"
	"sync"
)

// Why the logarithm and the power are computed from the exact rational
//
// A float64 holds 53 bits, so converting an exact operand such as 1 + 1e-20
// rounds it to exactly 1 and every digit that mattered is gone before the
// function runs. ln(1 + 1e-20) = 1e-20 and (1 + 1e-20)^1e20 = e both depend on
// exactly those digits.
//
// ln, log, exp and the non-exact powers therefore work from the exact rational
// operand and never from its float64 image:
//
//   - ln x reduces x = m * 2^k with 3/4 <= m <= 3/2, then sums the atanh series
//     ln m = 2 atanh(z), z = (m-1)/(m+1). z is formed as an exact rational and only
//     then converted, so it keeps full relative precision however close m is to 1
//     (there is no subtraction of nearly equal floats anywhere).
//   - e^y reduces y = k ln 2 + r with |r| <= ln2/2, sums the Taylor series of
//     e^(r/256) and squares the result eight times.
//   - x^y is exp(y ln x) in that arithmetic. The product y ln x is formed in 192
//     bits, so a huge exponent no longer multiplies a float64 rounding error.
//
// Only the final value is rounded to float64 (and then to its shortest decimal,
// see fromFloat). The working precision is far above the 53 bits kept, so the
// result is the correctly rounded float64 in all but pathological ties.

// mathPrec is the working precision, in bits, of ln and exp. About 57 decimal
// digits: well above the 17 that survive the float64 bridge.
const mathPrec = 192

// expLimit bounds the argument of exp. e^800 is about 1e347, above the supported
// 1e308, and e^-800 is below 1e-308, so beyond it the result is out of range.
const expLimit = 800

var (
	ln2Once  sync.Once
	ln2Value *big.Float

	threeHalves    = big.NewRat(3, 2)
	threeQuarters  = big.NewRat(3, 4)
	oneRat         = big.NewRat(1, 1)
	atanhTermLimit = -(mathPrec + 4)
)

func newFloat() *big.Float { return new(big.Float).SetPrec(mathPrec) }

func floatFromRat(r *big.Rat) *big.Float { return newFloat().SetRat(r) }

// ln2 returns ln 2 = 2 atanh(1/3) to mathPrec bits, computed once.
func ln2() *big.Float {
	ln2Once.Do(func() {
		third := newFloat().Quo(newFloat().SetInt64(1), newFloat().SetInt64(3))
		ln2Value = atanh(third)
		ln2Value.SetMantExp(ln2Value, 1)
	})
	return ln2Value
}

// atanh sums z + z^3/3 + z^5/5 + ... for |z| < 1/3.
func atanh(z *big.Float) *big.Float {
	sum := newFloat().Set(z)
	zz := newFloat().Mul(z, z)
	power := newFloat().Set(z)
	for n := int64(3); ; n += 2 {
		power.Mul(power, zz)
		term := newFloat().Quo(power, newFloat().SetInt64(n))
		if term.Sign() == 0 {
			break
		}
		sum.Add(sum, term)
		if term.MantExp(nil) < sum.MantExp(nil)+atanhTermLimit {
			break
		}
	}
	return sum
}

// shiftRat multiplies r by 2^s in place.
func shiftRat(r *big.Rat, s int) {
	switch {
	case s > 0:
		r.Mul(r, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(s))))
	case s < 0:
		r.Quo(r, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(-s))))
	}
}

// lnRat returns ln x for a positive rational x.
func lnRat(x *big.Rat) *big.Float {
	k := x.Num().BitLen() - x.Denom().BitLen() // x / 2^k lies in (1/2, 2)
	m := new(big.Rat).Set(x)
	shiftRat(m, -k)
	switch {
	case m.Cmp(threeHalves) > 0:
		shiftRat(m, -1)
		k++
	case m.Cmp(threeQuarters) < 0:
		shiftRat(m, 1)
		k--
	}

	z := new(big.Rat).Quo(new(big.Rat).Sub(m, oneRat), new(big.Rat).Add(m, oneRat))
	res := atanh(floatFromRat(z))
	res.SetMantExp(res, 1) // ln m = 2 atanh z
	if k != 0 {
		res.Add(res, newFloat().Mul(newFloat().SetInt64(int64(k)), ln2()))
	}
	return res
}

// expFloat returns e^y for |y| <= expLimit.
func expFloat(y *big.Float) *big.Float {
	q := newFloat().Quo(y, ln2())
	qf, _ := q.Float64()
	k := int(math.Round(qf))
	r := newFloat().Sub(y, newFloat().Mul(newFloat().SetInt64(int64(k)), ln2()))
	r.SetMantExp(r, -8) // e^r = (e^(r/256))^256

	sum := newFloat().SetInt64(1)
	term := newFloat().SetInt64(1)
	for n := int64(1); ; n++ {
		term.Mul(term, r)
		term.Quo(term, newFloat().SetInt64(n))
		if term.Sign() == 0 || term.MantExp(nil) < atanhTermLimit {
			break
		}
		sum.Add(sum, term)
	}
	for range 8 {
		sum.Mul(sum, sum)
	}
	return sum.SetMantExp(sum, k)
}

// expNumber returns e^y for an exact or already formed exponent y, as a Number.
func expNumber(y *big.Float) (Number, error) {
	yf, _ := y.Float64()
	if yf > expLimit || yf < -expLimit {
		return Number{}, errOutOfRange()
	}
	return fromBig(expFloat(y), true)
}

// fromBig bridges a high-precision result back into a Number, rounded to
// GuardDigits (34) significant digits. The working precision is about 57 digits,
// so every digit kept is correct. Keeping 34 rather than the 17 of a float64
// means a result a hair away from a rational one stays visibly different: for
// example log(1000.0000000000001, 10) is 3.00000000000000004..., not 3.
// Infinity and a magnitude outside the supported range are OUT_OF_RANGE, and so
// is zero when nonZero is set.
func fromBig(f *big.Float, nonZero bool) (Number, error) {
	if f.IsInf() {
		return Number{}, errOutOfRange()
	}
	if f.Sign() == 0 {
		if nonZero {
			return Number{}, errOutOfRange()
		}
		return Zero(), nil
	}
	if e := f.MantExp(nil); e > 1100 || e < -1100 {
		return Number{}, errOutOfRange()
	}
	r, _ := f.Rat(nil)
	return fromRat(roundSignificant(r, GuardDigits))
}
