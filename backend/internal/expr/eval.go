// Package expr turns an expression string into a syntax tree and evaluates it
// with the exact numeric core in calc. It reports syntax errors with positions
// and enforces the length and nesting limits.
package expr

import (
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// Options is the evaluation context. It is passed in, never global.
type Options struct {
	// Unit is the angle unit of sin, cos, tan and of asin, acos, atan results.
	// The zero value is degrees.
	Unit calc.AngleUnit
	// Ans is the value of the constant ans. The zero value is 0.
	Ans calc.Number
}

// Evaluate parses and evaluates the expression.
//
// Intermediate values stay exact (subject to the precision guard in calc), so
// 1/3*3 is exactly 1 inside a single expression. Errors raised while
// evaluating carry the position of the operator or function that failed.
func Evaluate(expression string, opts Options) (calc.Number, error) {
	tree, err := parse(expression)
	if err != nil {
		return calc.Number{}, err
	}
	c := &context{unit: opts.Unit, ans: opts.Ans}
	v, err := c.eval(tree)
	if err != nil {
		return calc.Number{}, err
	}
	return v.number(), nil
}

// value is an intermediate result. Most values are plain numbers. A value
// built from the constant pi by multiplying, dividing, negating, taking the
// absolute value of, adding like multiples to, or applying an identity (+ 0,
// - 0, * 1, / 1, ^ 1) keeps its exact rational coefficient of pi, so radian-mode
// trigonometry can see that pi/2 is exactly a quarter turn. This is a
// one-dimensional exact form (Q times pi), not a symbolic algebra system:
// anything else that touches pi, for example pi^2 or pi + 1, becomes a plain
// number.
type value struct {
	n    calc.Number // the plain number, or the coefficient when isPi
	isPi bool
}

func plain(n calc.Number) value { return value{n: n} }

// number returns the numeric value, with pi at 34 digits.
func (v value) number() calc.Number {
	if !v.isPi {
		return v.n
	}
	n, err := calc.Mul(v.n, calc.Pi())
	if err != nil { // a coefficient this large is never kept as a multiple
		return calc.Pi()
	}
	return n
}

// maxPiCoefficientBits keeps the coefficient small, so a pi multiple stays cheap.
const maxPiCoefficientBits = 256

// piMultiple returns coefficient * pi as a value.
func piMultiple(coef calc.Number) (value, error) {
	if coef.Sign() == 0 {
		return plain(calc.Zero()), nil
	}
	if coef.BitLen() > maxPiCoefficientBits {
		n, err := calc.Mul(coef, calc.Pi())
		return plain(n), err
	}
	return value{n: coef, isPi: true}, nil
}

type context struct {
	unit calc.AngleUnit
	ans  calc.Number
}

// angle converts a value to the angle the trigonometric functions take.
func (c *context) angle(v value) calc.Angle {
	switch {
	case c.unit == calc.Degrees:
		return calc.Angle{Value: v.number(), Unit: calc.Degrees}
	case v.isPi:
		return calc.Angle{Value: v.n, Unit: calc.PiRadians}
	default:
		return calc.Angle{Value: v.n, Unit: calc.Radians}
	}
}

// at attaches a position to an error that has none.
func at(err error, pos int) error {
	if err == nil {
		return nil
	}
	if e, ok := apperr.As(err); ok {
		if _, has := e.Position(); !has {
			return e.WithPosition(pos)
		}
	}
	return err
}

func (c *context) eval(n node) (value, error) {
	switch n := n.(type) {
	case numberNode:
		num, err := calc.ParseLiteral(literalText(n.text))
		return plain(num), at(err, n.pos)
	case constNode:
		switch n.name {
		case "pi":
			return value{n: calc.One(), isPi: true}, nil
		case "e":
			return plain(calc.E()), nil
		default:
			return plain(c.ans), nil
		}
	case unaryNode:
		x, err := c.eval(n.x)
		if err != nil {
			return value{}, err
		}
		if n.op == '+' {
			return x, nil
		}
		return value{n: calc.Neg(x.n), isPi: x.isPi}, nil
	case postfixNode:
		return c.evalPostfix(n)
	case binaryNode:
		return c.evalBinary(n)
	case callNode:
		return c.evalCall(n)
	}
	return value{}, apperr.New(apperr.KindInternal, apperr.CodeInternal, "Unexpected expression node")
}

func (c *context) evalPostfix(n postfixNode) (value, error) {
	x, err := c.eval(n.x)
	if err != nil {
		return value{}, err
	}
	if n.op == '%' {
		r, err := calc.Div(x.n, calc.FromInt(100))
		if err != nil {
			return value{}, at(err, n.pos)
		}
		return value{n: r, isPi: x.isPi}, nil
	}
	f, err := calc.Factorial(x.number())
	return plain(f), at(err, n.pos)
}

func (c *context) evalCall(n callNode) (value, error) {
	args := make([]value, len(n.args))
	for i, a := range n.args {
		v, err := c.eval(a)
		if err != nil {
			return value{}, err
		}
		args[i] = v
	}
	v, err := functions[strings.ToLower(n.name)].call(c, args)
	return v, at(err, n.pos)
}

func (c *context) evalBinary(n binaryNode) (value, error) {
	l, err := c.eval(n.l)
	if err != nil {
		return value{}, err
	}
	r, err := c.eval(n.r)
	if err != nil {
		return value{}, err
	}
	v, err := binary(n.op, l, r)
	return v, at(err, n.pos)
}

// binary applies an operator, keeping a multiple of pi where it is exact:
// sums and differences of two multiples, a multiple times or over a plain
// number, and the ratio of two multiples (which is a plain rational).
func binary(op byte, l, r value) (value, error) {
	switch op {
	case '+', '-':
		// Adding or subtracting zero is an identity, so pi + 0 is still pi.
		if l.isPi && isZero(r) {
			return l, nil
		}
		if isZero(l) && r.isPi {
			if op == '-' {
				return value{n: calc.Neg(r.n), isPi: true}, nil
			}
			return r, nil
		}
		if l.isPi && r.isPi {
			f := calc.Add
			if op == '-' {
				f = calc.Sub
			}
			coef, err := f(l.n, r.n)
			if err != nil {
				return value{}, err
			}
			return piMultiple(coef)
		}
		f := calc.Add
		if op == '-' {
			f = calc.Sub
		}
		n, err := f(l.number(), r.number())
		return plain(n), err
	case '*':
		switch {
		case l.isPi && !r.isPi:
			return times(l.n, r.n)
		case !l.isPi && r.isPi:
			return times(r.n, l.n)
		}
		n, err := calc.Mul(l.number(), r.number())
		return plain(n), err
	case '/':
		switch {
		case l.isPi && !r.isPi:
			coef, err := calc.Div(l.n, r.n)
			if err != nil {
				return value{}, err
			}
			return piMultiple(coef)
		case l.isPi && r.isPi:
			n, err := calc.Div(l.n, r.n)
			return plain(n), err
		}
		n, err := calc.Div(l.number(), r.number())
		return plain(n), err
	default: // '^'
		// A power of one is an identity: pi^1 is pi.
		if l.isPi && !r.isPi && r.n.Equal(calc.One()) {
			return l, nil
		}
		n, err := calc.Pow(l.number(), r.number())
		return plain(n), err
	}
}

// isZero reports whether v is the plain number 0.
func isZero(v value) bool { return !v.isPi && v.n.Sign() == 0 }

func times(coef, factor calc.Number) (value, error) {
	c, err := calc.Mul(coef, factor)
	if err != nil {
		return value{}, err
	}
	return piMultiple(c)
}
