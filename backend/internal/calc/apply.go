package calc

import (
	"math/big"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

const (
	CodeUnknownOperation    = "UNKNOWN_OPERATION"
	CodeInvalidOperandCount = "INVALID_OPERAND_COUNT"
)

// Apply validates the operation and its arity before parsing any operands.
// Numeric work uses the same exact Number representation as the expression engine.
func Apply(operation string, operands []string) (Number, error) {
	min, max := 2, 2
	switch operation {
	case "add", "subtract", "multiply", "divide", "power":
	case "sqrt", "negate":
		min, max = 1, 1
	case "percent":
		min = 1
	default:
		return Number{}, apperr.New(apperr.KindInvalidInput, CodeUnknownOperation, "Unknown operation")
	}
	if len(operands) < min || len(operands) > max {
		return Number{}, apperr.New(apperr.KindInvalidInput, CodeInvalidOperandCount, "Wrong number of operands for this operation")
	}
	a, err := Parse(operands[0])
	if err != nil {
		return Number{}, err
	}
	var b Number
	if len(operands) == 2 {
		b, err = Parse(operands[1])
		if err != nil {
			return Number{}, err
		}
	}
	switch operation {
	case "add":
		return Add(a, b)
	case "subtract":
		return Sub(a, b)
	case "multiply":
		return Mul(a, b)
	case "divide":
		return Div(a, b)
	case "power":
		return Pow(a, b)
	case "sqrt":
		return Sqrt(a)
	case "negate":
		return Neg(a), nil
	default:
		// Apply the percentage as one rational calculation so an intermediate
		// product cannot overflow or be rounded before the division by 100.
		r := new(big.Rat).Set(a.rat())
		if len(operands) == 2 {
			r.Mul(r, b.rat())
		}
		return fromRat(r.Quo(r, big.NewRat(100, 1)))
	}
}
