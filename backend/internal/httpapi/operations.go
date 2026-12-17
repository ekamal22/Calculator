package httpapi

import (
	"net/http"

	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// OperationApplier is the numeric service consumed by this endpoint.
type OperationApplier interface {
	Apply(operation string, operands []string) (calc.Number, error)
}
type calcApplier struct{}

func (calcApplier) Apply(operation string, operands []string) (calc.Number, error) {
	return calc.Apply(operation, operands)
}

// Operations is the Simple mode endpoint group.
type Operations struct{ applier OperationApplier }

func NewOperations() Operations                             { return NewOperationsWith(calcApplier{}) }
func NewOperationsWith(applier OperationApplier) Operations { return Operations{applier: applier} }

type operationsRequest struct {
	Operation *string        `json:"operation"`
	Operands  *[]NumberInput `json:"operands"`
}
type operationsResponse struct {
	Operation string   `json:"operation"`
	Operands  []string `json:"operands"`
	Result    string   `json:"result"`
	Exact     string   `json:"exact"`
}

func (o Operations) Register(r *Router) { r.Handle(http.MethodPost, "/operations", o.handle) }
func (o Operations) handle(w http.ResponseWriter, r *http.Request) error {
	var req operationsRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if req.Operation == nil {
		return invalidRequest("Field \"operation\" is required")
	}
	if req.Operands == nil {
		return invalidRequest("Field \"operands\" is required")
	}
	operands := make([]string, len(*req.Operands))
	for i, v := range *req.Operands {
		operands[i] = v.String()
	}
	result, err := o.applier.Apply(*req.Operation, operands)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, operationsResponse{Operation: *req.Operation, Operands: operands, Result: result.Display(), Exact: result.Token()})
	return nil
}
