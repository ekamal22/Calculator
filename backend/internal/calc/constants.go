package calc

import (
	"math/big"
	"sync"
)

// piDecimal and eDecimal are the constants pi and e at 34 significant digits.
const (
	piDecimal = "3.141592653589793238462643383279503"
	eDecimal  = "2.718281828459045235360287471352662"
)

var (
	piNumber = mustLiteral(piDecimal)
	eNumber  = mustLiteral(eDecimal)
)

func mustLiteral(s string) Number {
	n, err := ParseLiteral(s)
	if err != nil {
		panic("calc: invalid constant " + s)
	}
	return n
}

// Pi returns pi at 34 significant digits.
func Pi() Number { return piNumber }

// E returns Euler's number at 34 significant digits.
func E() Number { return eNumber }

// highPrecision is the working precision, in bits, of angle reduction. It
// covers the largest supported magnitude (about 2^1024) with room to spare.
const highPrecision = 1700

var (
	piHighOnce  sync.Once
	piHighValue *big.Float
)

// piHigh returns pi to about 500 decimal digits, computed once with Machin's
// formula pi = 16 atan(1/5) - 4 atan(1/239) in fixed-point integer arithmetic.
// Radian angle reduction needs it so a large angle keeps accurate low digits.
func piHigh() *big.Float {
	piHighOnce.Do(func() {
		const guard = 64
		scale := new(big.Int).Lsh(big.NewInt(1), highPrecision+guard)
		pi := new(big.Int).Mul(big.NewInt(16), arctanInv(5, scale))
		pi.Sub(pi, new(big.Int).Mul(big.NewInt(4), arctanInv(239, scale)))
		f := new(big.Float).SetPrec(highPrecision).SetInt(pi)
		piHighValue = f.Quo(f, new(big.Float).SetPrec(highPrecision).SetInt(scale))
	})
	return piHighValue
}

// arctanInv returns atan(1/n) * scale as a fixed-point integer.
func arctanInv(n int64, scale *big.Int) *big.Int {
	bn := big.NewInt(n)
	n2 := new(big.Int).Mul(bn, bn)
	power := new(big.Int).Quo(scale, bn) // scale / n^(2k+1)
	sum := new(big.Int).Set(power)
	for k := int64(1); ; k++ {
		power.Quo(power, n2)
		if power.Sign() == 0 {
			break
		}
		term := new(big.Int).Quo(power, big.NewInt(2*k+1))
		if k%2 == 1 {
			sum.Sub(sum, term)
		} else {
			sum.Add(sum, term)
		}
	}
	return sum
}
