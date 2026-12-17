package calc

import (
	"math/big"
	"strconv"
	"strings"
)

// Display returns the string shown to people: at most 15 significant digits,
// rounded half away from zero, trailing zeros removed. It is plain decimal when
// the decimal exponent is between -7 and 20 inclusive and JavaScript-style
// scientific notation (1.5e+30, 1e-8) otherwise. Negative zero never appears
// and formatting does not depend on the locale.
//
// The display string is for people only; it is never parsed back into a value.
func (n Number) Display() string {
	r := n.rat()
	if r.Sign() == 0 {
		return "0"
	}
	abs := new(big.Rat).Abs(r)
	m, e := roundDigits(abs, DisplayDigits)
	digits := strings.TrimRight(m.String(), "0")
	if digits == "" {
		digits = "0"
	}

	var b strings.Builder
	if r.Sign() < 0 {
		b.WriteByte('-')
	}
	switch {
	case e >= -7 && e <= 20:
		writePlain(&b, digits, e)
	default:
		b.WriteString(digits[:1])
		if len(digits) > 1 {
			b.WriteByte('.')
			b.WriteString(digits[1:])
		}
		b.WriteByte('e')
		if e >= 0 {
			b.WriteByte('+')
		}
		b.WriteString(strconv.Itoa(e))
	}
	return b.String()
}

// writePlain writes digits (no trailing zeros) as a plain decimal where the
// first digit has decimal exponent e.
func writePlain(b *strings.Builder, digits string, e int) {
	switch {
	case e < 0:
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", -e-1))
		b.WriteString(digits)
	case len(digits) <= e+1:
		b.WriteString(digits)
		b.WriteString(strings.Repeat("0", e+1-len(digits)))
	default:
		b.WriteString(digits[:e+1])
		b.WriteByte('.')
		b.WriteString(digits[e+1:])
	}
}
