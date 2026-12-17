package calc

import (
	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"testing"
)

func TestApply(t *testing.T) {
	cases := []struct {
		operation string
		operands  []string
		exact     string
	}{
		{"add", []string{"0.1", "0.2"}, "3/10"}, {"subtract", []string{"5", "7"}, "-2"},
		{"multiply", []string{"1/3", "3"}, "1"}, {"divide", []string{"1", "3"}, "1/3"},
		{"power", []string{"3", "2"}, "9"}, {"sqrt", []string{"9"}, "3"}, {"negate", []string{"1/3"}, "-1/3"},
		{"percent", []string{"50"}, "1/2"}, {"percent", []string{"200", "10"}, "20"}, {"percent", []string{"200", "-10"}, "-20"},
		{"percent", []string{"1e307", "100"}, ""}, {"percent", []string{"1e-307", "100"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.operation+"/"+tc.operands[0], func(t *testing.T) {
			got, err := Apply(tc.operation, tc.operands)
			if err != nil {
				t.Fatal(err)
			}
			if tc.exact != "" && got.Token() != tc.exact {
				t.Errorf("got %s, want %s", got.Token(), tc.exact)
			}
			if tc.exact == "" {
				want, err := Parse(tc.operands[0])
				if err != nil || !got.Equal(want) {
					t.Errorf("got %s, want %s", got, want)
				}
			}
			back, err := Parse(got.Token())
			if err != nil || !back.Equal(got) {
				t.Fatalf("cannot round trip %s: %v", got, err)
			}
		})
	}
}

func TestApplyErrors(t *testing.T) {
	cases := []struct {
		operation string
		operands  []string
		code      string
	}{
		{"bogus", nil, CodeUnknownOperation}, {"add", nil, CodeInvalidOperandCount}, {"negate", []string{"1", "2"}, CodeInvalidOperandCount}, {"percent", []string{"1", "2", "3"}, CodeInvalidOperandCount},
		{"add", []string{"abc", "1"}, apperr.CodeInvalidOperand}, {"add", []string{"1", "NaN"}, apperr.CodeInvalidOperand}, {"divide", []string{"1", "0"}, apperr.CodeDivisionByZero}, {"sqrt", []string{"-4"}, apperr.CodeDomainError}, {"multiply", []string{"1e307", "100"}, apperr.CodeOutOfRange},
	}
	for _, tc := range cases {
		_, err := Apply(tc.operation, tc.operands)
		e, ok := apperr.As(err)
		if !ok || e.Code != tc.code {
			t.Errorf("%s %v: %v, want %s", tc.operation, tc.operands, err, tc.code)
		}
	}
}
