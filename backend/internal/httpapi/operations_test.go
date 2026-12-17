package httpapi

import (
	"github.com/ekamal22/Calculator/backend/internal/calc"
	"net/http"
	"testing"
)

func init() {
	registerFixture("operations.json", func(t *testing.T, _ string) http.Handler { return newTestHandler(t, NewOperations()) })
}

func TestOperationsRequestValidation(t *testing.T) {
	h := newTestHandler(t, NewOperations())
	cases := []struct {
		body   string
		status int
		code   string
	}{
		{`{}`, 400, "INVALID_REQUEST"}, {`{"operation":"add"}`, 400, "INVALID_REQUEST"}, {`{"operation":"add","operands":null}`, 400, "INVALID_REQUEST"}, {`{"operation":"add","operands":[null,"1"]}`, 400, "INVALID_REQUEST"},
		{`{"operation":"add","operands":[true,"1"]}`, 400, "INVALID_REQUEST"}, {`{"operation":"add","operands":[1,2],"other":true}`, 400, "INVALID_REQUEST"},
		{`{"operation":"add","operands":[]}`, 400, "INVALID_OPERAND_COUNT"}, {`{"operation":"sqrt","operands":["-1"]}`, 422, "DOMAIN_ERROR"},
	}
	for _, tc := range cases {
		rec := postJSON(h, "/api/v1/operations", tc.body)
		if rec.Code != tc.status || decodeErr(t, rec).Error.Code != tc.code {
			t.Errorf("%s: %d %s", tc.body, rec.Code, rec.Body.String())
		}
	}
	rec := do(h, http.MethodGet, "/api/v1/operations", "", "")
	if rec.Code != 405 || rec.Header().Get("Allow") != "POST" {
		t.Errorf("GET: %d %s", rec.Code, rec.Body.String())
	}
}

type stubApplier struct {
	operation string
	operands  []string
}

func (s *stubApplier) Apply(op string, args []string) (calc.Number, error) {
	s.operation, s.operands = op, args
	return calc.FromInt(42), nil
}
func TestOperationsApplierInjection(t *testing.T) {
	s := &stubApplier{}
	h := newTestHandler(t, NewOperationsWith(s))
	rec := postJSON(h, "/api/v1/operations", `{"operation":"add","operands":[1.25,"3/4"]}`)
	if rec.Code != 200 || s.operation != "add" || len(s.operands) != 2 || s.operands[0] != "1.25" || s.operands[1] != "3/4" {
		t.Fatalf("response %d %s, stub %+v", rec.Code, rec.Body.String(), s)
	}
}
