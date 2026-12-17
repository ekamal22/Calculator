package calc

import (
	"math"
	"math/big"
)

// AngleUnit says how the value of an Angle is measured.
type AngleUnit int

// The angle units.
const (
	// Degrees measures the angle in degrees.
	Degrees AngleUnit = iota
	// Radians measures the angle in radians.
	Radians
	// PiRadians marks an angle that is an exact rational multiple of pi
	// radians: the Value is the coefficient, so 1/2 means pi/2. It lets
	// sin(pi) be exactly 0 without any tolerance and without symbolic algebra:
	// the angle is simply 180 * Value degrees.
	PiRadians
)

// Angle is an angle with its unit.
type Angle struct {
	Value Number
	Unit  AngleUnit
}

// Why the trigonometric functions are exact where they are
//
// Every angle is reduced as angle = 90 degrees * quadrant + r with |r| <= 45
// degrees. For degrees and for rational multiples of pi the reduction is done
// in exact rational arithmetic. For plain radians it is done with pi held to
// about 500 digits, which is what keeps sin(1e15) accurate. After reduction the
// only remainders with rational sine, cosine or tangent are:
//
//	sin r: r = 0 gives 0, r = +-30 gives +-1/2
//	cos r: r = 0 gives 1
//	tan r: r = 0 gives 0, r = +-45 gives +-1
//
// The quadrant then maps these to the exact value of the original angle
// (sin 150 = cos 60 = 1/2 and so on). A remainder of exactly zero in an odd
// quadrant makes tan undefined, so tan(90) and tan(pi/2) are DOMAIN_ERROR by
// exact arithmetic, never by a tolerance. Every other angle is evaluated in
// float64 from the small remainder.

// reduction is an angle split into quadrant and remainder.
type reduction struct {
	quadrant int      // 0..3, the multiple of 90 degrees removed
	deg      *big.Rat // exact remainder in degrees, nil for plain radians
	rad      float64  // remainder in radians for plain radians
	zero     bool     // the remainder is exactly zero
}

func reduce(a Angle) reduction {
	switch a.Unit {
	case Radians:
		return reduceRadians(a.Value.rat())
	case PiRadians:
		d := new(big.Rat).Mul(a.Value.rat(), big.NewRat(180, 1))
		return reduceDegrees(d)
	default:
		return reduceDegrees(a.Value.rat())
	}
}

func reduceDegrees(d *big.Rat) reduction {
	// k = round(d / 90) = floor(d/90 + 1/2)
	t := new(big.Rat).Quo(d, big.NewRat(90, 1))
	t.Add(t, big.NewRat(1, 2))
	k := new(big.Int).Div(t.Num(), t.Denom()) // Euclidean division: floor for a positive divisor
	r := new(big.Rat).Sub(d, new(big.Rat).Mul(new(big.Rat).SetInt(k), big.NewRat(90, 1)))
	return reduction{quadrant: int(new(big.Int).Mod(k, big.NewInt(4)).Int64()), deg: r, zero: r.Sign() == 0}
}

func reduceRadians(x *big.Rat) reduction {
	if x.Sign() == 0 {
		return reduction{zero: true}
	}
	bx := new(big.Float).SetPrec(highPrecision).SetRat(x)
	halfPi := new(big.Float).SetPrec(highPrecision).Quo(piHigh(), big.NewFloat(2))
	t := new(big.Float).SetPrec(highPrecision).Quo(bx, halfPi)
	t.Add(t, big.NewFloat(0.5))
	k, _ := t.Int(nil) // truncates toward zero; convert to floor
	if t.Sign() < 0 && !t.IsInt() {
		k.Sub(k, big.NewInt(1))
	}
	kf := new(big.Float).SetPrec(highPrecision).SetInt(k)
	r := new(big.Float).SetPrec(highPrecision).Sub(bx, kf.Mul(kf, halfPi))
	rf, _ := r.Float64()
	return reduction{quadrant: int(new(big.Int).Mod(k, big.NewInt(4)).Int64()), rad: rf}
}

// radians returns the remainder in radians.
func (r reduction) radians() float64 {
	if r.deg == nil {
		return r.rad
	}
	f, _ := r.deg.Float64()
	return f * (math.Pi / 180)
}

// wholeDegrees returns the exact remainder as an int64 when it is a whole
// number of degrees, else ok is false. It is used only for the table lookups
// on exact remainders listed above.
func (r reduction) wholeDegrees() (int64, bool) {
	if r.deg == nil || !r.deg.IsInt() || !r.deg.Num().IsInt64() {
		return 0, false
	}
	return r.deg.Num().Int64(), true
}

func (r reduction) sin() (Number, error) {
	if r.zero {
		return Zero(), nil
	}
	if d, ok := r.wholeDegrees(); ok && (d == 30 || d == -30) {
		return FromFrac(d/30, 2), nil
	}
	return fromFloat(math.Sin(r.radians()), false)
}

func (r reduction) cos() (Number, error) {
	if r.zero {
		return One(), nil
	}
	return fromFloat(math.Cos(r.radians()), false)
}

// tan returns the tangent of the remainder, which is never undefined because
// |r| <= 45 degrees.
func (r reduction) tan() (Number, error) {
	if r.zero {
		return Zero(), nil
	}
	if d, ok := r.wholeDegrees(); ok && (d == 45 || d == -45) {
		return FromInt(d / 45), nil
	}
	return fromFloat(math.Tan(r.radians()), false)
}

// negCot returns -1/tan(r), which is tan of the angle a quarter turn further.
func (r reduction) negCot() (Number, error) {
	if r.zero {
		return Number{}, errDomain("The tangent is undefined at this angle")
	}
	if d, ok := r.wholeDegrees(); ok && (d == 45 || d == -45) {
		return FromInt(-d / 45), nil
	}
	return fromFloat(-1/math.Tan(r.radians()), false)
}

// Sin returns the sine of the angle.
func Sin(a Angle) (Number, error) {
	r := reduce(a)
	switch r.quadrant {
	case 0:
		return r.sin()
	case 1:
		return r.cos()
	case 2:
		return negate(r.sin())
	default:
		return negate(r.cos())
	}
}

// Cos returns the cosine of the angle.
func Cos(a Angle) (Number, error) {
	r := reduce(a)
	switch r.quadrant {
	case 0:
		return r.cos()
	case 1:
		return negate(r.sin())
	case 2:
		return negate(r.cos())
	default:
		return r.sin()
	}
}

// Tan returns the tangent of the angle. It is a DOMAIN_ERROR where the
// tangent is undefined (90 degrees, pi/2 and their odd multiples).
func Tan(a Angle) (Number, error) {
	r := reduce(a)
	if r.quadrant%2 == 0 {
		return r.tan()
	}
	return r.negCot()
}

func negate(n Number, err error) (Number, error) {
	if err != nil {
		return Number{}, err
	}
	return Neg(n), nil
}

// exactAngle pairs a rational argument with the exact angle, in degrees, that
// an inverse function returns for it.
type exactAngle struct {
	arg *big.Rat
	deg int64
}

var (
	asinExact = []exactAngle{{big.NewRat(0, 1), 0}, {big.NewRat(1, 2), 30}, {big.NewRat(-1, 2), -30}, {big.NewRat(1, 1), 90}, {big.NewRat(-1, 1), -90}}
	acosExact = []exactAngle{{big.NewRat(1, 1), 0}, {big.NewRat(1, 2), 60}, {big.NewRat(0, 1), 90}, {big.NewRat(-1, 2), 120}, {big.NewRat(-1, 1), 180}}
	atanExact = []exactAngle{{big.NewRat(0, 1), 0}, {big.NewRat(1, 1), 45}, {big.NewRat(-1, 1), -45}}
)

// inverse returns the angle for an exactly known argument, as degrees or as a
// rational multiple of pi, or ok=false.
func inverse(table []exactAngle, x Number, to AngleUnit) (Angle, bool) {
	for _, e := range table {
		if x.rat().Cmp(e.arg) != 0 {
			continue
		}
		if to == Degrees {
			return Angle{Value: FromInt(e.deg), Unit: Degrees}, true
		}
		if e.deg == 0 {
			return Angle{Value: Zero(), Unit: Radians}, true
		}
		return Angle{Value: FromFrac(e.deg, 180), Unit: PiRadians}, true
	}
	return Angle{}, false
}

func inverseFloat(v float64, to AngleUnit) (Angle, error) {
	if to == Degrees {
		v *= 180 / math.Pi
	}
	n, err := fromFloat(v, false)
	if err != nil {
		return Angle{}, err
	}
	return Angle{Value: n, Unit: to}, nil
}

// cosAsin returns sqrt(1 - x^2) = cos(asin x) for |x| <= 1. The factors 1 - x
// and 1 + x are formed exactly and only then converted, so an argument a hair
// inside the domain edge (1 - 1e-20) keeps the digits that decide the angle:
// math.Asin of the float64 nearest to it would answer pi/2 and math.Acos 0.
func cosAsin(x Number) float64 {
	lo, _ := new(big.Rat).Sub(oneRat, x.rat()).Float64()
	hi, _ := new(big.Rat).Add(oneRat, x.rat()).Float64()
	return math.Sqrt(lo * hi)
}

// Asin returns the arcsine in the requested unit (Degrees or Radians). The
// result is exact at 0, +-1/2 and +-1; in radians such a result is returned as
// a multiple of pi. It needs -1 <= x <= 1.
func Asin(x Number, to AngleUnit) (Angle, error) {
	if new(big.Rat).Abs(x.rat()).Cmp(big.NewRat(1, 1)) > 0 {
		return Angle{}, errDomain("asin is only defined for values from -1 to 1")
	}
	if a, ok := inverse(asinExact, x, to); ok {
		return a, nil
	}
	return inverseFloat(math.Atan2(x.float(), cosAsin(x)), to)
}

// Acos returns the arccosine; see Asin. Exact at 1, 1/2, 0, -1/2 and -1.
func Acos(x Number, to AngleUnit) (Angle, error) {
	if new(big.Rat).Abs(x.rat()).Cmp(big.NewRat(1, 1)) > 0 {
		return Angle{}, errDomain("acos is only defined for values from -1 to 1")
	}
	if a, ok := inverse(acosExact, x, to); ok {
		return a, nil
	}
	return inverseFloat(math.Atan2(cosAsin(x), x.float()), to)
}

// Atan returns the arctangent; see Asin. Exact at 0 and +-1.
func Atan(x Number, to AngleUnit) (Angle, error) {
	if a, ok := inverse(atanExact, x, to); ok {
		return a, nil
	}
	return inverseFloat(math.Atan(x.float()), to)
}

// Sinh returns the hyperbolic sine.
func Sinh(x Number) (Number, error) { return hyper(math.Sinh, x) }

// Cosh returns the hyperbolic cosine.
func Cosh(x Number) (Number, error) { return hyper(math.Cosh, x) }

// Tanh returns the hyperbolic tangent.
func Tanh(x Number) (Number, error) { return hyper(math.Tanh, x) }

func hyper(f func(float64) float64, x Number) (Number, error) {
	if x.Sign() == 0 {
		v := f(0)
		return fromFloat(v, false)
	}
	return fromFloat(f(x.float()), false)
}
