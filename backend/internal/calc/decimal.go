package calc

import (
	"math/big"
	"strings"
)

// MaxFixedPlaces is the largest number of decimal places FixedString accepts;
// larger requests are clamped. It keeps the work for one call bounded.
const MaxFixedPlaces = 30

// FixedString returns the value rounded half away from zero to the given
// number of decimal places, as a plain decimal with exactly that many digits
// after the point (none, and no point, for zero places). It never uses
// scientific notation and never returns a negative zero, so a small negative
// value that rounds to nothing prints as "0.00", not "-0.00".
//
// Rounding is done once, on the exact rational, so it cannot disagree with a
// second rounding of an already rounded string. It is meant for money amounts;
// it does not change Display or any other existing output.
func (n Number) FixedString(places int) string {
	places = min(max(places, 0), MaxFixedPlaces)
	r := n.rat()

	scaled := new(big.Rat).Mul(new(big.Rat).Abs(r), new(big.Rat).SetInt(pow10(places)))
	scaled.Add(scaled, big.NewRat(1, 2))
	// scaled is positive, so truncating division is the floor: round-half-up on
	// the magnitude is round-half-away-from-zero on the value.
	units := new(big.Int).Quo(scaled.Num(), scaled.Denom())

	digits := units.String()
	var b strings.Builder
	if r.Sign() < 0 && units.Sign() != 0 {
		b.WriteByte('-')
	}
	if places == 0 {
		b.WriteString(digits)
		return b.String()
	}
	if len(digits) <= places {
		digits = strings.Repeat("0", places-len(digits)+1) + digits
	}
	b.WriteString(digits[:len(digits)-places])
	b.WriteByte('.')
	b.WriteString(digits[len(digits)-places:])
	return b.String()
}

// SignificantString returns the value rounded half away from zero to the given
// number of significant digits (at least one), as a plain decimal with
// trailing zeros removed. Unlike Display it never switches to scientific
// notation, which suits a unit rate such as 0.0000507425.
func (n Number) SignificantString(digits int) string {
	digits = max(digits, 1)
	r := n.rat()
	if r.Sign() == 0 {
		return "0"
	}
	m, e := roundDigits(new(big.Rat).Abs(r), digits)
	trimmed := strings.TrimRight(m.String(), "0")
	if trimmed == "" {
		trimmed = "0"
	}
	var b strings.Builder
	if r.Sign() < 0 {
		b.WriteByte('-')
	}
	writePlain(&b, trimmed, e)
	return b.String()
}
