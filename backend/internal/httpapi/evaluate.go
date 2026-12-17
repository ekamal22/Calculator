package httpapi

import (
	"net/http"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"github.com/ekamal22/Calculator/backend/internal/calc"
	"github.com/ekamal22/Calculator/backend/internal/expr"
)

// Angle unit names on the wire.
const (
	unitDegrees = "degrees"
	unitRadians = "radians"
)

// Evaluator is what the evaluate endpoint needs from the expression engine.
type Evaluator interface {
	Evaluate(expression string, opts expr.Options) (calc.Number, error)
}

// exprEvaluator adapts the expr package to Evaluator.
type exprEvaluator struct{}

func (exprEvaluator) Evaluate(expression string, opts expr.Options) (calc.Number, error) {
	return expr.Evaluate(expression, opts)
}

// Evaluate is the Scientific mode endpoint group: POST /evaluate.
type Evaluate struct {
	evaluator Evaluator
}

// NewEvaluate returns the endpoint backed by the real expression engine.
func NewEvaluate() Evaluate { return Evaluate{evaluator: exprEvaluator{}} }

// NewEvaluateWith returns the endpoint backed by the given evaluator.
func NewEvaluateWith(e Evaluator) Evaluate { return Evaluate{evaluator: e} }

type evaluateRequest struct {
	Expression *string      `json:"expression"`
	AngleUnit  *string      `json:"angleUnit"`
	Ans        *NumberInput `json:"ans"`
}

type evaluateResponse struct {
	Expression string `json:"expression"`
	AngleUnit  string `json:"angleUnit"`
	Result     string `json:"result"`
	Exact      string `json:"exact"`
}

// Register implements Feature.
func (e Evaluate) Register(r *Router) {
	r.Handle(http.MethodPost, "/evaluate", e.handle)
}

func (e Evaluate) handle(w http.ResponseWriter, r *http.Request) error {
	var req evaluateRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if req.Expression == nil {
		return invalidRequest("Field \"expression\" is required")
	}

	unit, unitName := calc.Degrees, unitDegrees
	if req.AngleUnit != nil {
		switch *req.AngleUnit {
		case unitDegrees:
		case unitRadians:
			unit, unitName = calc.Radians, unitRadians
		default:
			return apperr.New(apperr.KindInvalidInput, apperr.CodeInvalidAngleUnit,
				"angleUnit must be \"degrees\" or \"radians\"")
		}
	}

	opts := expr.Options{Unit: unit}
	if req.Ans != nil {
		ans, err := calc.Parse(req.Ans.String())
		if err != nil {
			return err
		}
		opts.Ans = ans
	}

	result, err := e.evaluator.Evaluate(*req.Expression, opts)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, evaluateResponse{
		Expression: *req.Expression,
		AngleUnit:  unitName,
		Result:     result.Display(),
		Exact:      result.Token(),
	})
	return nil
}
