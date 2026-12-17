package expr

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"github.com/ekamal22/Calculator/backend/internal/calc"
)

// checkInvariants asserts what must hold for every input, valid or not: no
// panic, bounded time, a coded error or a result whose exact token is accepted
// again as input with the same value, and a bounded display string.
func checkInvariants(t *testing.T, input string, opts Options) {
	t.Helper()
	start := time.Now()
	n, err := Evaluate(input, opts)
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("Evaluate(%q) took %v", input, d)
	}
	if err != nil {
		e, ok := apperr.As(err)
		if !ok {
			t.Fatalf("Evaluate(%q) returned an uncoded error: %v", input, err)
		}
		if e.Message == "" || e.Code == "" {
			t.Fatalf("Evaluate(%q) returned an empty code or message: %+v", input, e)
		}
		return
	}
	tok := n.Token()
	if len(tok) > calc.MaxTokenLength {
		t.Fatalf("Evaluate(%q) token has %d characters", input, len(tok))
	}
	back, perr := calc.Parse(tok)
	if perr != nil {
		t.Fatalf("Evaluate(%q) = %s, which Parse rejects: %v", input, tok, perr)
	}
	if !back.Equal(n) {
		t.Fatalf("Evaluate(%q): Parse(Token(x)) differs from x (%s)", input, tok)
	}
	if len(n.Display()) > 40 {
		t.Fatalf("Evaluate(%q) display %q is too long", input, n.Display())
	}
}

func FuzzEvaluate(f *testing.F) {
	seeds := []string{
		"", "1+2", "2(3+4)", "-2^2", "2^3^2", "sin(pi)", "log(8,2)", "5!", "50%", "1e3", "2e", "ans*3",
		"((((1))))", "9^9^9^9", "1/0", "sqrt(-1)", "171!", "tan(pi/2)", "2 -3", "2(-3)", "π×π", "1..2",
		"log(", "sin(", ")", "(", "1e999999999", "0^0", "(-8)^(1/3)", "asin(2)", "1.5e30*1e300",
		"2^1000", "sin(1e300)", "atan(1e300)", "1/3*3", "e^e^e", "100!", "cosh(1000)",
	}
	for _, s := range seeds {
		f.Add(s, false)
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, input string, radians bool) {
		unit := calc.Degrees
		if radians {
			unit = calc.Radians
		}
		checkInvariants(t, input, Options{Unit: unit, Ans: calc.FromFrac(1, 3)})
	})
}

// TestRandomExpressions runs a deterministic generator through the same
// invariants as the fuzzer, so the guarantees are checked on every test run.
func TestRandomExpressions(t *testing.T) {
	rng := rand.New(rand.NewSource(20261216))
	atoms := []string{
		"0", "1", "2", "3", "7", "10", "0.5", ".25", "1e3", "1e-3", "123456789", "0.1", "pi", "e", "ans", "π",
		"1e300", "1e-300", "99999999999999999999", "1/3", "170", "0.333333333333333",
	}
	binary := []string{"+", "-", "*", "/", "^", "×", "÷", " ", ""}
	funcs := []string{"sin", "cos", "tan", "asin", "acos", "atan", "sinh", "cosh", "tanh", "sqrt", "cbrt", "abs", "exp", "ln", "log", "log2"}
	postfix := []string{"!", "%", ""}

	var gen func(depth int) string
	gen = func(depth int) string {
		if depth == 0 || rng.Intn(5) == 0 {
			return atoms[rng.Intn(len(atoms))] + postfix[rng.Intn(len(postfix))]
		}
		switch rng.Intn(5) {
		case 0:
			return "(" + gen(depth-1) + ")"
		case 1:
			f := funcs[rng.Intn(len(funcs))]
			if f == "log" && rng.Intn(2) == 0 {
				return f + "(" + gen(depth-1) + "," + gen(depth-1) + ")"
			}
			return f + "(" + gen(depth-1) + ")"
		case 2:
			return "-" + gen(depth-1)
		default:
			return gen(depth-1) + binary[rng.Intn(len(binary))] + gen(depth-1)
		}
	}
	var ok, failed int
	for i := 0; i < 6000; i++ {
		src := gen(1 + rng.Intn(5))
		opts := Options{Unit: calc.AngleUnit(rng.Intn(2)), Ans: calc.FromFrac(-7, 3)}
		checkInvariants(t, src, opts)
		if _, err := Evaluate(src, opts); err == nil {
			ok++
		} else {
			failed++
		}
	}
	if ok < 500 || failed < 500 {
		t.Errorf("generator is unbalanced: %d successes, %d errors", ok, failed)
	}
}

// Adversarial inputs that would be slow or large without the limits.
func TestAdversarialInputsAreBounded(t *testing.T) {
	cases := []string{
		"9^9^9^9", "9^9^9", "(1+1/99999999999999999999999999999)^1000",
		strings.Repeat("(1+1/9999999999999999999999)^1000*", 12) + "1",
		strings.Repeat("2^", 200) + "2",
		strings.Repeat("-", 500) + "1",
		strings.Repeat("(", 64) + "1" + strings.Repeat(")", 64),
		strings.Repeat("170!*", 100) + "1",
		strings.Repeat("sin(", 60) + "1" + strings.Repeat(")", 60),
		"1e999999999999999999", "0.5^1000000", "123456789^123456789", "(1/3)^1000", "1000000007^170",
		strings.Repeat("9", 500), strings.Repeat("1/", 200) + "3",
	}
	for _, c := range cases {
		checkInvariants(t, c, Options{})
	}
}
