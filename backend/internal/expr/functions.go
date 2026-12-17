package expr

import (
	"fmt"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// function describes a callable name: its arity and how it is evaluated.
type function struct {
	minArgs, maxArgs int
	call             func(c *context, args []value) (value, error)
}

func (f function) arity() string {
	switch {
	case f.minArgs == f.maxArgs && f.minArgs == 1:
		return "1 argument"
	case f.minArgs == f.maxArgs:
		return fmt.Sprintf("%d arguments", f.minArgs)
	default:
		return fmt.Sprintf("%d or %d arguments", f.minArgs, f.maxArgs)
	}
}

func isConstant(name string) bool {
	return name == "pi" || name == "e" || name == "ans"
}

// plain1 adapts a one-argument calc function that returns a plain number.
func plain1(f func(calc.Number) (calc.Number, error)) function {
	return function{1, 1, func(_ *context, a []value) (value, error) {
		n, err := f(a[0].number())
		return plain(n), err
	}}
}

// trig adapts sin, cos and tan. In radian mode an exact multiple of pi is
// passed to calc as such, which is what makes sin(pi) exactly 0.
func trig(f func(calc.Angle) (calc.Number, error)) function {
	return function{1, 1, func(c *context, a []value) (value, error) {
		n, err := f(c.angle(a[0]))
		return plain(n), err
	}}
}

// inverseTrig adapts asin, acos and atan. A radian result that is an exact
// multiple of pi stays one, so sin(asin(1/2)) is exactly 1/2 in radian mode.
func inverseTrig(f func(calc.Number, calc.AngleUnit) (calc.Angle, error)) function {
	return function{1, 1, func(c *context, a []value) (value, error) {
		ang, err := f(a[0].number(), c.unit)
		if err != nil {
			return value{}, err
		}
		if ang.Unit == calc.PiRadians {
			return piMultiple(ang.Value)
		}
		return plain(ang.Value), nil
	}}
}

// functions lists every callable name, lower case.
var functions = map[string]function{
	"sqrt": plain1(calc.Sqrt),
	"cbrt": plain1(calc.Cbrt),
	// abs keeps a multiple of pi: |Q pi| = |Q| pi.
	"abs": {1, 1, func(_ *context, a []value) (value, error) {
		return value{n: calc.Abs(a[0].n), isPi: a[0].isPi}, nil
	}},
	"exp": plain1(calc.Exp),
	"ln":  plain1(calc.Ln),
	"log": {1, 2, func(_ *context, a []value) (value, error) {
		if len(a) == 1 {
			n, err := calc.Log10(a[0].number())
			return plain(n), err
		}
		n, err := calc.Log(a[0].number(), a[1].number())
		return plain(n), err
	}},
	"log2": plain1(calc.Log2),
	"sin":  trig(calc.Sin),
	"cos":  trig(calc.Cos),
	"tan":  trig(calc.Tan),
	"asin": inverseTrig(calc.Asin),
	"acos": inverseTrig(calc.Acos),
	"atan": inverseTrig(calc.Atan),
	"sinh": plain1(calc.Sinh),
	"cosh": plain1(calc.Cosh),
	"tanh": plain1(calc.Tanh),
}
