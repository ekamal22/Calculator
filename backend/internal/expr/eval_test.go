package expr

import (
	"testing"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
	"github.com/ekamal22/Calculator/backend/internal/calc"
)

type evalCase struct {
	in    string
	unit  calc.AngleUnit
	ans   string
	want  string // display string, or "" when an error is expected
	exact string // expected exact token, checked when non-empty
	code  string // expected error code
}

func runCases(t *testing.T, cases []evalCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			opts := Options{Unit: tc.unit}
			if tc.ans != "" {
				a, err := calc.Parse(tc.ans)
				if err != nil {
					t.Fatalf("bad ans %q: %v", tc.ans, err)
				}
				opts.Ans = a
			}
			got, err := Evaluate(tc.in, opts)
			if tc.code != "" {
				e, ok := apperr.As(err)
				if !ok || e.Code != tc.code {
					t.Fatalf("Evaluate(%q) = %v, %v; want error %s", tc.in, got, err, tc.code)
				}
				return
			}
			if err != nil {
				t.Fatalf("Evaluate(%q) error: %v", tc.in, err)
			}
			if d := got.Display(); d != tc.want {
				t.Errorf("Evaluate(%q) display = %q, want %q", tc.in, d, tc.want)
			}
			if tc.exact != "" && got.Token() != tc.exact {
				t.Errorf("Evaluate(%q) exact = %q, want %q", tc.in, got.Token(), tc.exact)
			}
		})
	}
}

// PRD section 8.2.
func TestPrecision(t *testing.T) {
	runCases(t, []evalCase{
		{in: "0.1 + 0.2", want: "0.3", exact: "3/10"},
		{in: "0.1 + 0.2 - 0.3", want: "0", exact: "0"},
		{in: "1 / 3", want: "0.333333333333333", exact: "1/3"},
		{in: "1/3*3", want: "1", exact: "1"},
		{in: "2/3*3", want: "2"},
		{in: "1/7*7", want: "1"},
		{in: "1/3 + 1/3 + 1/3", want: "1", exact: "1"},
		{in: "ans*3", ans: "1/3", want: "1", exact: "1"},
		{in: "ans", want: "0"},
		{in: "1/3 - 0.333333333333333", want: "3.33333333333333e-16"},
		{in: "(1/3)^2", want: "0.111111111111111", exact: "1/9"},
	})
}

// PRD section 8.3. Degree mode is the default.
func TestArithmeticAndFunctions(t *testing.T) {
	d, r := calc.Degrees, calc.Radians
	runCases(t, []evalCase{
		{in: "5 / 0", code: "DIVISION_BY_ZERO"},
		{in: "0 ^ 0", want: "1"},
		{in: "0 ^ -1", code: "DIVISION_BY_ZERO"},
		{in: "(-8) ^ 3", want: "-512"},
		{in: "8 ^ (1/3)", want: "2", exact: "2"},
		{in: "27 ^ (2/3)", want: "9", exact: "9"},
		{in: "4 ^ 0.5", want: "2", exact: "2"},
		{in: "(-8) ^ (1/3)", want: "-2", exact: "-2"},
		{in: "(-8) ^ 0.5", code: "DOMAIN_ERROR"},
		{in: "2 ^ 0.5", want: "1.4142135623731"},
		{in: "sqrt(2)", want: "1.4142135623731"},
		{in: "sqrt(0.25)", want: "0.5", exact: "1/2"},
		{in: "cbrt(-27)", want: "-3", exact: "-3"},
		{in: "sqrt(-1)", code: "DOMAIN_ERROR"},
		{in: "ln(0)", code: "DOMAIN_ERROR"},
		{in: "ln(-1)", code: "DOMAIN_ERROR"},
		{in: "ln(1)", want: "0"},
		{in: "log(1000)", want: "3", exact: "3"},
		{in: "log(1000) - 3", want: "0", exact: "0"},
		{in: "log(0.001)", want: "-3", exact: "-3"},
		{in: "log(8, 2)", want: "3", exact: "3"},
		{in: "log(81, 3)", want: "4", exact: "4"},
		{in: "log(5, 5)", want: "1", exact: "1"},
		{in: "log(2, 8)", want: "0.333333333333333"},
		{in: "log(8, 1)", code: "DOMAIN_ERROR"},
		{in: "log(8, 0)", code: "DOMAIN_ERROR"},
		{in: "log(8, -2)", code: "DOMAIN_ERROR"},
		{in: "log(-8, 2)", code: "DOMAIN_ERROR"},
		{in: "log(0, 2)", code: "DOMAIN_ERROR"},
		{in: "log(8, 2, 3)", code: "SYNTAX_ERROR"},
		{in: "log()", code: "SYNTAX_ERROR"},
		{in: "log2(8)", want: "3", exact: "3"},
		{in: "log(1, 7)", want: "0", exact: "0"},
		{in: "log(1/8, 2)", want: "-3", exact: "-3"},
		{in: "log(8, 1/2)", want: "-3", exact: "-3"},
		{in: "asin(2)", code: "DOMAIN_ERROR"},
		{in: "sin(30)", unit: d, want: "0.5", exact: "1/2"},
		{in: "sin(30)*2 - 1", unit: d, want: "0", exact: "0"},
		{in: "cos(60)", unit: d, want: "0.5", exact: "1/2"},
		{in: "cos(90)", unit: d, want: "0", exact: "0"},
		{in: "sin(180)", unit: d, want: "0", exact: "0"},
		{in: "tan(45)", unit: d, want: "1", exact: "1"},
		{in: "tan(90)", unit: d, code: "DOMAIN_ERROR"},
		{in: "sin(45)", unit: d, want: "0.707106781186548"},
		{in: "asin(1)", unit: d, want: "90", exact: "90"},
		{in: "asin(0.5)", unit: d, want: "30", exact: "30"},
		{in: "acos(0.5)", unit: d, want: "60", exact: "60"},
		{in: "atan(1)", unit: d, want: "45", exact: "45"},
		{in: "sin(pi)", unit: r, want: "0", exact: "0"},
		{in: "5!", want: "120"},
		{in: "0!", want: "1"},
		{in: "3.5!", code: "DOMAIN_ERROR"},
		{in: "(-1)!", code: "DOMAIN_ERROR"},
		{in: "171!", code: "OUT_OF_RANGE"},
		{in: "10 ^ 308", code: "OUT_OF_RANGE"},
		{in: "10 ^ 400", code: "OUT_OF_RANGE"},
		{in: "50%", want: "0.5"},
		{in: "-2 ^ 2", want: "-4"},
		{in: "2 ^ 3 ^ 2", want: "512"},
		{in: "2 ^ -1", want: "0.5"},
		{in: "2(3+4)", want: "14"},
		{in: "2pi", want: "6.28318530717959"},
		{in: "2e3", want: "2000"},
		{in: "2e", want: "5.43656365691809"},
		{in: "1/2(3)", want: "1.5"},
		{in: "8/2(2+2)", want: "16"},
	})
}

// The canonical angles of the clarified requirements, in radian mode.
func TestRadianCanonicalAngles(t *testing.T) {
	r := calc.Radians
	runCases(t, []evalCase{
		{in: "sin(pi)", unit: r, want: "0", exact: "0"},
		{in: "cos(pi/2)", unit: r, want: "0", exact: "0"},
		{in: "tan(pi/2)", unit: r, code: "DOMAIN_ERROR"},
		{in: "tan(3pi/2)", unit: r, code: "DOMAIN_ERROR"},
		{in: "tan(-pi/2)", unit: r, code: "DOMAIN_ERROR"},
		{in: "tan(pi)", unit: r, want: "0", exact: "0"},
		{in: "tan(pi/4)", unit: r, want: "1", exact: "1"},
		{in: "sin(pi/6)", unit: r, want: "0.5", exact: "1/2"},
		{in: "sin(pi/2)", unit: r, want: "1", exact: "1"},
		{in: "sin(2pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(2*pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(pi*2)", unit: r, want: "0", exact: "0"},
		{in: "sin(100pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(-pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(π)", unit: r, want: "0", exact: "0"},
		{in: "cos(pi)", unit: r, want: "-1", exact: "-1"},
		{in: "cos(2pi)", unit: r, want: "1", exact: "1"},
		{in: "cos(pi/3)", unit: r, want: "0.5", exact: "1/2"},
		{in: "cos(pi/2 + pi/2)", unit: r, want: "-1", exact: "-1"},
		{in: "sin(pi/6 + pi/3)", unit: r, want: "1", exact: "1"},
		{in: "sin(pi - pi/6)", unit: r, want: "0.5", exact: "1/2"},
		{in: "sin(3pi/2)", unit: r, want: "-1", exact: "-1"},
		{in: "sin(5pi/6)", unit: r, want: "0.5", exact: "1/2"},
		{in: "cos(pi/4)", unit: r, want: "0.707106781186548"},
		{in: "sin(pi/4)", unit: r, want: "0.707106781186548"},
		{in: "sin(pi%)", unit: r, want: "0.0314107590781283"},
		{in: "sin(0)", unit: r, want: "0", exact: "0"},
		{in: "cos(0)", unit: r, want: "1", exact: "1"},
		{in: "sin(1)", unit: r, want: "0.841470984807897"},
		{in: "cos(1)", unit: r, want: "0.54030230586814"},
		{in: "tan(1)", unit: r, want: "1.5574077246549"},
		// Plain numbers near a multiple of pi are not special: the answer is the
		// true, tiny sine, accurate because the reduction uses pi to 500 digits.
		{in: "sin(3.14159265358979)", unit: r, want: "3.23846264338328e-15"},
		{in: "sin(pi + 0)", unit: r, want: "0", exact: "0"},
		// Inverse functions return exact multiples of pi where they exist.
		{in: "asin(0.5)", unit: r, want: "0.523598775598299"},
		{in: "sin(asin(0.5))", unit: r, want: "0.5", exact: "1/2"},
		{in: "tan(acos(0))", unit: r, code: "DOMAIN_ERROR"},
		{in: "sin(2*atan(1))", unit: r, want: "1", exact: "1"},
		{in: "acos(-1)", unit: r, want: "3.14159265358979"},
		{in: "cos(acos(-1))", unit: r, want: "-1", exact: "-1"},
		{in: "acos(2)", unit: r, code: "DOMAIN_ERROR"},
	})
}

// pi is a plain number as soon as it is combined with anything but a rational.
func TestPiLosesTagWhenCombined(t *testing.T) {
	r := calc.Radians
	runCases(t, []evalCase{
		{in: "sin(pi^2)", unit: r, want: "-0.430301217000092"},
		{in: "sin(pi + 1)", unit: r, want: "-0.841470984807897"},
		{in: "pi/pi", unit: r, want: "1", exact: "1"},
		{in: "pi*pi", unit: r, want: "9.86960440108936"},
		{in: "pi", unit: r, want: "3.14159265358979"},
		{in: "sin(pi)", unit: calc.Degrees, want: "0.0548036651487895"},
	})
}

// Degree mode treats pi as the number 3.14159... degrees.
func TestDegreeSpecialAngles(t *testing.T) {
	d := calc.Degrees
	runCases(t, []evalCase{
		{in: "sin(0)", unit: d, want: "0", exact: "0"},
		{in: "sin(90)", unit: d, want: "1", exact: "1"},
		{in: "sin(150)", unit: d, want: "0.5", exact: "1/2"},
		{in: "sin(210)", unit: d, want: "-0.5", exact: "-1/2"},
		{in: "sin(270)", unit: d, want: "-1", exact: "-1"},
		{in: "sin(330)", unit: d, want: "-0.5", exact: "-1/2"},
		{in: "sin(-30)", unit: d, want: "-0.5", exact: "-1/2"},
		{in: "sin(390)", unit: d, want: "0.5", exact: "1/2"},
		{in: "sin(360000030)", unit: d, want: "0.5", exact: "1/2"},
		{in: "cos(0)", unit: d, want: "1", exact: "1"},
		{in: "cos(120)", unit: d, want: "-0.5", exact: "-1/2"},
		{in: "cos(180)", unit: d, want: "-1", exact: "-1"},
		{in: "cos(240)", unit: d, want: "-0.5", exact: "-1/2"},
		{in: "cos(270)", unit: d, want: "0", exact: "0"},
		{in: "cos(300)", unit: d, want: "0.5", exact: "1/2"},
		{in: "cos(45)", unit: d, want: "0.707106781186548"},
		{in: "cos(30)", unit: d, want: "0.866025403784439"},
		{in: "sin(60)", unit: d, want: "0.866025403784439"},
		{in: "tan(0)", unit: d, want: "0", exact: "0"},
		{in: "tan(135)", unit: d, want: "-1", exact: "-1"},
		{in: "tan(180)", unit: d, want: "0", exact: "0"},
		{in: "tan(225)", unit: d, want: "1", exact: "1"},
		{in: "tan(270)", unit: d, code: "DOMAIN_ERROR"},
		{in: "tan(-90)", unit: d, code: "DOMAIN_ERROR"},
		{in: "tan(450)", unit: d, code: "DOMAIN_ERROR"},
		{in: "tan(60)", unit: d, want: "1.73205080756888"},
		{in: "tan(30)", unit: d, want: "0.577350269189626"},
		{in: "sin(0.5)", unit: d, want: "0.00872653549837394"},
		{in: "asin(0)", unit: d, want: "0", exact: "0"},
		{in: "asin(-1)", unit: d, want: "-90", exact: "-90"},
		{in: "asin(-0.5)", unit: d, want: "-30", exact: "-30"},
		{in: "acos(1)", unit: d, want: "0", exact: "0"},
		{in: "acos(0)", unit: d, want: "90", exact: "90"},
		{in: "acos(-0.5)", unit: d, want: "120", exact: "120"},
		{in: "acos(-1)", unit: d, want: "180", exact: "180"},
		{in: "atan(0)", unit: d, want: "0", exact: "0"},
		{in: "atan(-1)", unit: d, want: "-45", exact: "-45"},
		{in: "asin(0.3)", unit: d, want: "17.4576031237221"},
		{in: "atan(2)", unit: d, want: "63.434948822922"},
	})
}

func TestHyperbolicAndMisc(t *testing.T) {
	runCases(t, []evalCase{
		{in: "sinh(0)", want: "0", exact: "0"},
		{in: "cosh(0)", want: "1", exact: "1"},
		{in: "tanh(0)", want: "0", exact: "0"},
		{in: "sinh(1)", want: "1.1752011936438"},
		{in: "cosh(1)", want: "1.54308063481524"},
		{in: "tanh(1)", want: "0.761594155955765"},
		{in: "exp(0)", want: "1", exact: "1"},
		{in: "exp(1)", want: "2.71828182845905"},
		{in: "e", want: "2.71828182845905"},
		{in: "ln(e)", want: "1"},
		{in: "abs(-3.5)", want: "3.5", exact: "7/2"},
		{in: "cbrt(2)", want: "1.25992104989487"},
		{in: "ln(2)", want: "0.693147180559945"},
		{in: "SIN(30)", want: "0.5"},
		{in: "Ans+1", ans: "2", want: "3"},
		{in: "10%", want: "0.1", exact: "1/10"},
		{in: "200*10%", want: "20"},
		{in: "3!2", want: "12"},
		{in: "2!!", want: "2"},
		{in: "(1+2)(3+4)", want: "21"},
		{in: "50%2", want: "1"},
		{in: "2×3÷4−1", want: "0.5"},
		{in: "1.5", want: "1.5"},
		{in: ".5", want: "0.5"},
		{in: "5.", want: "5"},
		{in: "1e3", want: "1000"},
		{in: "1E3", want: "1000"},
		{in: "2e-3", want: "0.002"},
		{in: "2e+3", want: "2000"},
		{in: "2 e", want: "5.43656365691809"},
		{in: "2 e-3", want: "2.43656365691809"},
		{in: "2e*3", want: "16.3096909707543"},
		{in: "pi e", want: "8.53973422267357"},
		{in: "2^0.5^2", want: "1.18920711500272"},
		{in: "0^0.5", want: "0"},
		{in: "0^-0.5", code: "DIVISION_BY_ZERO"},
		{in: "1000000*1000000", want: "1000000000000"},
		{in: "123456789012*987654321098", want: "1.21932631136586e+23"},
		{in: "0.00000001", want: "1e-8"},
		{in: "0.0000001", want: "0.0000001"},
		{in: "100000000000000000000", want: "100000000000000000000"},
		{in: "1000000000000000000000", want: "1e+21"},
		{in: "1.5e30", want: "1.5e+30"},
		{in: "-0", want: "0"},
		{in: "0*-1", want: "0"},
		{in: "(-8)^(2/3)", want: "4", exact: "4"},
		{in: "(-8)^(1/3)", want: "-2"},
		{in: "(-32)^(3/5)", want: "-8", exact: "-8"},
		{in: "(-2)^(1/3)", want: "-1.25992104989487"},
		{in: "(-2)^0.2", want: "-1.14869835499704"},
		{in: "(-2)^0.25", code: "DOMAIN_ERROR"},
		{in: "(1/4)^(-1/2)", want: "2", exact: "2"},
		{in: "2^(-2)", want: "0.25", exact: "1/4"},
		{in: "(-2)^(-3)", want: "-0.125", exact: "-1/8"},
		{in: "2^1000", want: "1.07150860718627e+301"},
		{in: "2^1024", code: "OUT_OF_RANGE"},
		{in: "2^-1074", code: "OUT_OF_RANGE"},
		{in: "1^100000000", want: "1", exact: "1"},
		{in: "2^100000000", code: "OUT_OF_RANGE"},
		{in: "(-1)^1000001", want: "-1", exact: "-1"},
		{in: "0.5^2000", code: "OUT_OF_RANGE"},
		{in: "1e307*10", code: "OUT_OF_RANGE"},
		{in: "1e-307/100", code: "OUT_OF_RANGE"},
		{in: "1e-307/10", want: "1e-308"},
		{in: "1e400", code: "OUT_OF_RANGE"},
		{in: "1e-400", code: "OUT_OF_RANGE"},
		{in: "1e999999999", code: "OUT_OF_RANGE"},
		{in: "exp(710)", code: "OUT_OF_RANGE"},
		{in: "exp(-800)", code: "OUT_OF_RANGE"},
		{in: "sqrt(1e300)", want: "1e+150", exact: "1" + zeros(150)},
		{in: "log(1e300)", want: "300", exact: "300"},
		{in: "log(2^1000, 2)", want: "1000"},
		{in: "log2(2^-1000)", want: "-1000"},
		{in: "log(10^-307)", want: "-307", exact: "-307"},
		{in: "log(0.1,0.01)", want: "0.5"},
	})
}

func zeros(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = '0'
	}
	return string(b)
}

// Binary operators, unary signs and implicit multiplication are distinguished
// by position alone (the grammar notes in parser.go).
func TestSignsAndImplicitMultiplication(t *testing.T) {
	runCases(t, []evalCase{
		{in: "2 -3", want: "-1"},
		{in: "2-3", want: "-1"},
		{in: "2 - -3", want: "5"},
		{in: "2--3", want: "5"},
		{in: "2+-3", want: "-1"},
		{in: "2*-3", want: "-6"},
		{in: "2(-3)", want: "-6"},
		{in: "2(+3)", want: "6"},
		{in: "(2)-3", want: "-1"},
		{in: "(2) -3", want: "-1"},
		{in: "-(2)-3", want: "-5"},
		{in: "--3", want: "3"},
		{in: "+-+3", want: "-3"},
		{in: "-+-3", want: "3"},
		{in: "2^-3", want: "0.125"},
		{in: "2^+3", want: "8"},
		{in: "-3^2", want: "-9"},
		{in: "(-3)^2", want: "9"},
		{in: "-3!", want: "-6"},
		{in: "2 3 - 1", code: "SYNTAX_ERROR"},
		{in: "2 (3) -1", want: "5"},
		{in: "pi -1", want: "2.14159265358979"},
		{in: "pi(-1)", want: "-3.14159265358979"},
		{in: "e-1", want: "1.71828182845905"},
		{in: "2e-1", want: "0.2"},
		{in: "2 e -1", want: "4.43656365691809"},
		{in: "ans-1", ans: "5", want: "4"},
		{in: "ans(-1)", ans: "5", want: "-5"},
		{in: "-ans", ans: "5", want: "-5"},
		{in: "2ans", ans: "5", want: "10"},
		{in: "ans ans", ans: "5", want: "25"},
		{in: "3%(2)", want: "0.06"},
		{in: "2sqrt(9)", want: "6"},
		{in: "sqrt(9)2", want: "6"},
		{in: "sqrt(4)sqrt(9)", want: "6"},
		{in: "2 sin(30)", want: "1"},
		{in: "-2(3)", want: "-6"},
		{in: "-2^2(3)", want: "-12"},
		{in: "2^2(3)", want: "12"},
		{in: "2^3(2)", want: "16"},
		{in: "1/2*3", want: "1.5"},
		{in: "1/2 3", code: "SYNTAX_ERROR"},
		{in: "6/2/3", want: "1"},
		{in: "2-3-4", want: "-5"},
		{in: "2^2^3", want: "256"},
		{in: "100/10/5", want: "2"},
		{in: "2*3+4*5", want: "26"},
		{in: "2+3*4^2", want: "50"},
	})
}

// PRD section 8.4.
func TestSyntaxErrors(t *testing.T) {
	cases := []struct {
		in   string
		code string
		pos  int
	}{
		{"", "SYNTAX_ERROR", 0},
		{"   ", "SYNTAX_ERROR", 0},
		{"2 +", "SYNTAX_ERROR", 3},
		{"(1 + 2", "SYNTAX_ERROR", 0},
		{"1 + 2)", "SYNTAX_ERROR", 5},
		{"2 ** 3", "SYNTAX_ERROR", 2},
		{"foo(2)", "UNKNOWN_IDENTIFIER", 0},
		{"2 + foo", "UNKNOWN_IDENTIFIER", 4},
		{"sin()", "SYNTAX_ERROR", 0},
		{"sin(1, 2)", "SYNTAX_ERROR", 0},
		{"2 * sin(1, 2)", "SYNTAX_ERROR", 4},
		{"sin 30", "SYNTAX_ERROR", 0},
		{"1..2", "SYNTAX_ERROR", 2},
		{"1.2.3", "SYNTAX_ERROR", 3},
		{"2 $ 3", "SYNTAX_ERROR", 2},
		{"2 + * 3", "SYNTAX_ERROR", 4},
		{"* 3", "SYNTAX_ERROR", 0},
		{"2 ^", "SYNTAX_ERROR", 3},
		{"()", "SYNTAX_ERROR", 1},
		{"sin(30", "SYNTAX_ERROR", 3},
		{"log(8,)", "SYNTAX_ERROR", 6},
		{"log(,2)", "SYNTAX_ERROR", 4},
		{"2,3", "SYNTAX_ERROR", 1},
		{"5/0", "DIVISION_BY_ZERO", 1},
		{"1 + sqrt(-4)", "DOMAIN_ERROR", 4},
		{"1e400 + 1", "OUT_OF_RANGE", 0},
		{"π π π x", "UNKNOWN_IDENTIFIER", 6},
		{"2x", "UNKNOWN_IDENTIFIER", 1},
		{"pi2", "UNKNOWN_IDENTIFIER", 0},
		{"1 + 2 3", "SYNTAX_ERROR", 6},
		{"٣", "SYNTAX_ERROR", 0},
		{"2 + ", "SYNTAX_ERROR", 4},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			_, err := Evaluate(tc.in, Options{})
			e, ok := apperr.As(err)
			if !ok {
				t.Fatalf("Evaluate(%q) error = %v, want coded error %s", tc.in, err, tc.code)
			}
			if e.Code != tc.code {
				t.Fatalf("Evaluate(%q) code = %s (%s), want %s", tc.in, e.Code, e.Message, tc.code)
			}
			if pos, has := e.Position(); !has || pos != tc.pos {
				t.Errorf("Evaluate(%q) position = %d, %v; want %d (%s)", tc.in, pos, has, tc.pos, e.Message)
			}
		})
	}
}

func TestPositionsCountCodePoints(t *testing.T) {
	// Two multi-byte characters precede the error: positions are not byte offsets.
	_, err := Evaluate("π×π + foo", Options{})
	e, _ := apperr.As(err)
	if pos, _ := e.Position(); e.Code != "UNKNOWN_IDENTIFIER" || pos != 6 {
		t.Fatalf("got %v at %d, want UNKNOWN_IDENTIFIER at 6", e, pos)
	}
}

func TestLimits(t *testing.T) {
	long := make([]rune, MaxLength+1)
	for i := range long {
		long[i] = '1'
	}
	ok := string(long[:MaxLength])
	// 512 digits is out of range, but it is not "too complex".
	if _, err := Evaluate(ok, Options{}); hasCode(err, "EXPRESSION_TOO_COMPLEX") {
		t.Errorf("512 characters must be accepted by the length check")
	}
	if _, err := Evaluate(string(long), Options{}); !hasCode(err, "EXPRESSION_TOO_COMPLEX") {
		t.Errorf("513 characters: got %v, want EXPRESSION_TOO_COMPLEX", err)
	}

	nest := func(n int) string {
		return repeat("(", n) + "1" + repeat(")", n)
	}
	if got, err := Evaluate(nest(MaxDepth), Options{}); err != nil || got.Display() != "1" {
		t.Errorf("depth %d: got %v, %v; want 1", MaxDepth, got, err)
	}
	if _, err := Evaluate(nest(MaxDepth+1), Options{}); !hasCode(err, "EXPRESSION_TOO_COMPLEX") {
		t.Errorf("depth %d: got %v, want EXPRESSION_TOO_COMPLEX", MaxDepth+1, err)
	}
	calls := repeat("abs(", MaxDepth+1) + "1" + repeat(")", MaxDepth+1)
	if _, err := Evaluate(calls, Options{}); !hasCode(err, "EXPRESSION_TOO_COMPLEX") {
		t.Errorf("nested calls: got %v, want EXPRESSION_TOO_COMPLEX", err)
	}
	// Characters, not bytes: 300 two-byte characters are under the limit.
	if _, err := Evaluate(repeat("π", 300), Options{}); hasCode(err, "EXPRESSION_TOO_COMPLEX") {
		t.Errorf("multi-byte characters must be counted as characters")
	}
}

func hasCode(err error, code string) bool {
	e, ok := apperr.As(err)
	return ok && e.Code == code
}

func repeat(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}

// Parse structure is asserted independently of numeric results.
func TestParseStructure(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1+2*3", "(+ 1 (* 2 3))"},
		{"1-2-3", "(- (- 1 2) 3)"},
		{"2^3^2", "(^ 2 (^ 3 2))"},
		{"-2^2", "(- (^ 2 2))"},
		{"2^-1", "(^ 2 (- 1))"},
		{"2*-3", "(* 2 (- 3))"},
		{"2 -3", "(- 2 3)"},
		{"2(-3)", "(*i 2 (- 3))"},
		{"2(3+4)", "(*i 2 (+ 3 4))"},
		{"2pi", "(*i 2 pi)"},
		{"1/2(3)", "(*i (/ 1 2) 3)"},
		{"8/2(2+2)", "(*i (/ 8 2) (+ 2 2))"},
		{"3!2", "(*i (! 3) 2)"},
		{"50%", "(% 50)"},
		{"5!%", "(% (! 5))"},
		{"-5!", "(- (! 5))"},
		{"log(8, 2)", "(log 8 2)"},
		{"sin(30)cos(60)", "(*i (sin 30) (cos 60))"},
		{"2e3", "2e3"},
		{"2e", "(*i 2 e)"},
		{"π", "pi"},
		{"√(2)", "(sqrt 2)"},
		{"∛(8)", "(cbrt 8)"},
		{"sin⁻¹(1)", "(asin 1)"},
		{"2π", "(*i 2 pi)"},
		{"2×3÷4−1", "(- (/ (* 2 3) 4) 1)"},
		{"2^3!", "(^ 2 (! 3))"},
		{"2*3^2", "(* 2 (^ 3 2))"},
		{"-2*3", "(* (- 2) 3)"},
		{"2/-3", "(/ 2 (- 3))"},
		{"(1+2)(3+4)", "(*i (+ 1 2) (+ 3 4))"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			n, err := parse(tc.in)
			if err != nil {
				t.Fatalf("parse(%q): %v", tc.in, err)
			}
			if got := n.String(); got != tc.want {
				t.Errorf("parse(%q) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}

// Identity operations keep the exact multiple of pi, so they cannot change the
// answer of a trigonometric function.
func TestPiSurvivesIdentityOperations(t *testing.T) {
	r := calc.Radians
	runCases(t, []evalCase{
		{in: "sin(pi + 0)", unit: r, want: "0", exact: "0"},
		{in: "sin(0 + pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(pi - 0)", unit: r, want: "0", exact: "0"},
		{in: "sin(pi * 1)", unit: r, want: "0", exact: "0"},
		{in: "sin(1 * pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(pi / 1)", unit: r, want: "0", exact: "0"},
		{in: "sin(pi ^ 1)", unit: r, want: "0", exact: "0"},
		{in: "sin(+pi)", unit: r, want: "0", exact: "0"},
		{in: "sin((pi))", unit: r, want: "0", exact: "0"},
		{in: "sin(pi + 0 + 0 - 0)", unit: r, want: "0", exact: "0"},
		{in: "sin(0 - pi)", unit: r, want: "0", exact: "0"},
		{in: "sin(abs(pi))", unit: r, want: "0", exact: "0"},
		{in: "sin(abs(0 - pi))", unit: r, want: "0", exact: "0"},
		{in: "cos(pi / 2 + 0)", unit: r, want: "0", exact: "0"},
		{in: "cos(0 + pi/2)", unit: r, want: "0", exact: "0"},
		{in: "cos(abs(-pi/2))", unit: r, want: "0", exact: "0"},
		{in: "cos((pi/2)^1)", unit: r, want: "0", exact: "0"},
		{in: "tan(pi/2 + 0)", unit: r, code: "DOMAIN_ERROR"},
		{in: "tan(abs(0 - pi/2))", unit: r, code: "DOMAIN_ERROR"},
		{in: "sin(2 * pi + 0) + sin(pi - 0)", unit: r, want: "0", exact: "0"},
		{in: "sin(0 - pi / 6)", unit: r, want: "-0.5", exact: "-1/2"},
		// An identity must not change a value that is not a multiple of pi.
		{in: "abs(-2)", unit: r, want: "2", exact: "2"},
		{in: "abs(0 - 1/3)", unit: r, want: "0.333333333333333", exact: "1/3"},
		{in: "(1 + 0) ^ 1", unit: r, want: "1", exact: "1"},
		// Anything that is not an identity is an honest plain number, never
		// snapped: pi + 1e-30 is not a multiple of pi, so its sine is its own.
		{in: "sin(pi + 0.000000000000000000000000000001)", unit: r, want: "-1.0001158028306e-30"},
		{in: "sin(pi + 1e-7)", unit: r, want: "-9.99999999999998e-8"},
		// Degrees do not use the tag at all.
		{in: "sin(180 + 0)", want: "0", exact: "0"},
	})
}

// The reported numerical cases, end to end through the evaluator.
func TestOperandsCloseToOne(t *testing.T) {
	runCases(t, []evalCase{
		{in: "ln(1 + 1e-20)", want: "1e-20"},
		{in: "ln(1 - 1e-20)", want: "-1e-20"},
		{in: "log(2, 1 + 1e-20)", want: "69314718055994500000"},
		{in: "(1 + 1e-20)^1e20", want: "2.71828182845905"},
		{in: "(1 - 1e-20)^1e20", want: "0.367879441171442"},
		{in: "(1 + 1e-10)^1e10", want: "2.71828182832313"},
		{in: "1.000001^1000000.5", want: "2.71828182845927"},
		{in: "exp(ln(1 + 1e-20))", want: "1"},
		{in: "log(1000.0000000000001, 10) - 3", want: "4.34294481903252e-17"},
		{in: "sin(pi + 0)", unit: calc.Radians, want: "0", exact: "0"},
		{in: "acos(1 - 1e-20)", unit: calc.Radians, want: "1.4142135623731e-10"},
		{in: "asin(1 - 1e-20)", unit: calc.Radians, want: "1.57079632665348"},
	})
}

// ans is a plain number, so a pi it carries is the 34-digit value, not the
// symbol. This is a documented limitation, pinned here so it cannot drift.
func TestAnsDoesNotCarryPi(t *testing.T) {
	pi, err := Evaluate("pi", Options{Unit: calc.Radians})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Evaluate("sin(ans)", Options{Unit: calc.Radians, Ans: pi})
	if err != nil {
		t.Fatal(err)
	}
	if got.Display() != "-1.15802830600625e-34" {
		t.Errorf("sin(ans) after pi = %s", got.Display())
	}
}

// The notation the keypad shows is accepted next to the ASCII names, with the
// same results, and error positions still count code points.
func TestCalculatorNotation(t *testing.T) {
	r := calc.Radians
	runCases(t, []evalCase{
		{in: "√(16)", want: "4", exact: "4"},
		{in: "√(2)", want: "1.4142135623731"},
		{in: "∛(27)", want: "3", exact: "3"},
		{in: "∛(0−8)", want: "-2", exact: "-2"},
		{in: "2√(9)", want: "6", exact: "6"},
		{in: "√(√(16))", want: "2", exact: "2"},
		{in: "sin⁻¹(0.5)", want: "30", exact: "30"},
		{in: "cos⁻¹(0.5)", want: "60", exact: "60"},
		{in: "tan⁻¹(1)", want: "45", exact: "45"},
		{in: "SIN⁻¹(1)", want: "90", exact: "90"},
		{in: "sin(sin⁻¹(0.5))", unit: r, want: "0.5", exact: "1/2"},
		{in: "sin(π)", unit: r, want: "0", exact: "0"},
		{in: "sin(π ÷ 6)", unit: r, want: "0.5", exact: "1/2"},
		{in: "cos(π ÷ 2)", unit: r, want: "0", exact: "0"},
		{in: "tan(π ÷ 2)", unit: r, code: "DOMAIN_ERROR"},
		{in: "2 × π", want: "6.28318530717959"},
		{in: "5 − 2", want: "3", exact: "3"},
		{in: "Ans + 1", ans: "1/3", want: "1.33333333333333", exact: "4/3"},
		{in: "ANS × 3", ans: "1/3", want: "1", exact: "1"},
		{in: "10 ÷ 4", want: "2.5", exact: "5/2"},
		// Mixed notation and the plain ASCII forms mean the same.
		{in: "2×3 + 4*5 − 1 - 1 ÷ 1 / 1", want: "24", exact: "24"},
		{in: "sqrt(16) + cbrt(8) + asin(1)", want: "96", exact: "96"},
		{in: "pi", unit: r, want: "3.14159265358979"},
	})
	for _, tc := range []struct {
		in   string
		code string
		pos  int
	}{
		{"√9", "SYNTAX_ERROR", 0},
		{"2 × √9", "SYNTAX_ERROR", 4},
		{"√(−4)", "DOMAIN_ERROR", 0},
		{"1 ÷ 0", "DIVISION_BY_ZERO", 2},
		{"π × π + foo", "UNKNOWN_IDENTIFIER", 8},
		{"2 × × 3", "SYNTAX_ERROR", 4},
		{"sin⁻¹(2)", "DOMAIN_ERROR", 0},
		{"sin⁻¹", "SYNTAX_ERROR", 0},
		{"2⁻¹", "SYNTAX_ERROR", 1},
		{"exp⁻¹(1)", "SYNTAX_ERROR", 3},
	} {
		_, err := Evaluate(tc.in, Options{})
		e, ok := apperr.As(err)
		if !ok || e.Code != tc.code {
			t.Errorf("Evaluate(%q) = %v, want %s", tc.in, err, tc.code)
			continue
		}
		if pos, has := e.Position(); !has || pos != tc.pos {
			t.Errorf("Evaluate(%q) position = %d (%v), want %d", tc.in, pos, has, tc.pos)
		}
	}
}
