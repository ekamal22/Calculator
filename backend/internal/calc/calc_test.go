package calc

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

func must(t *testing.T, s string) Number {
	t.Helper()
	n, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return n
}

// ok returns a function that unwraps a (Number, error) pair, failing the test
// on error: ok(t)(Mul(a, b)).
func ok(t *testing.T) func(Number, error) Number {
	return func(n Number, err error) Number {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return n
	}
}

func code(err error) string {
	if e, ok := apperr.As(err); ok {
		return e.Code
	}
	return ""
}

func TestDisplay(t *testing.T) {
	cases := []struct{ in, want string }{
		{"0", "0"},
		{"-0", "0"},
		{"0.0", "0"},
		{"1", "1"},
		{"-1", "-1"},
		{"1/3", "0.333333333333333"},
		{"-1/3", "-0.333333333333333"},
		{"2/3", "0.666666666666667"}, // half away from zero, rounds up
		{"-2/3", "-0.666666666666667"},
		{"0.5", "0.5"},
		{"123456789012345", "123456789012345"},
		{"1234567890123456", "1234567890123460"},
		{"12345678901234567890", "12345678901234600000"},
		{"99999999999999999999", "100000000000000000000"},
		{"100000000000000000000", "100000000000000000000"},
		{"123456789012345678901", "123456789012346000000"},
		{"1234567890123456789012", "1.23456789012346e+21"},
		{"1000000000000000000000", "1e+21"},
		{"1.5e30", "1.5e+30"},
		{"1e-7", "0.0000001"},
		{"1.5e-7", "0.00000015"},
		{"1e-8", "1e-8"},
		{"-1e-8", "-1e-8"},
		{"1.23456789012345678e-9", "1.23456789012346e-9"},
		{"0.999999999999999", "0.999999999999999"},
		{"0.9999999999999995", "1"}, // rounds up across a power of ten
		{"0.99999999999999949", "0.999999999999999"},
		{"9.9999999999999995e-8", "0.0000001"},
		{"9.9999999999999995e-9", "1e-8"},
		{"0.1", "0.1"},
		{"100", "100"},
		{"1e20", "100000000000000000000"},
		{"1e21", "1e+21"},
		{"1e300", "1e+300"},
		{"123.456", "123.456"},
		{"0.000123", "0.000123"},
		{"2.5", "2.5"},
		{"0.00000012345", "0.00000012345"},
		{"1e-307", "1e-307"},
	}
	for _, tc := range cases {
		if got := must(t, tc.in).Display(); got != tc.want {
			t.Errorf("Display(%s) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDisplayNeverExceedsFifteenDigits(t *testing.T) {
	for _, s := range []string{"1/7", "22/7", "-355/113", "1/300000", "7000000/9", "123456789/1000003"} {
		d := must(t, s).Display()
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, strings.SplitN(strings.TrimPrefix(d, "-"), "e", 2)[0])
		digits = strings.TrimLeft(digits, "0")
		if len(digits) > DisplayDigits {
			t.Errorf("Display(%s) = %q has more than %d digits", s, d, DisplayDigits)
		}
	}
}

func TestParseAccepts(t *testing.T) {
	cases := []struct{ in, token string }{
		{"0", "0"},
		{"12", "12"},
		{"+12", "12"},
		{"-12", "-12"},
		{"1.5", "3/2"},
		{"1.", "1"},
		{".5", "1/2"},
		{"-.5", "-1/2"},
		{"1e3", "1000"},
		{"1E3", "1000"},
		{"1.5e+2", "150"},
		{"25e-2", "1/4"},
		{"0.1", "1/10"},
		{"1/3", "1/3"},
		{"2/4", "1/2"},
		{"-3/9", "-1/3"},
		{"+3/9", "1/3"},
		{"6/3", "2"},
		{"0/5", "0"},
		{"007", "7"},
		{"0.30000", "3/10"},
		{"1e0", "1"},
		{"1e-0", "1"},
		{"0e400", "0"},
		{"1e-308", "1/1" + strings.Repeat("0", 308)},
	}
	for _, tc := range cases {
		n, err := Parse(tc.in)
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tc.in, err)
			continue
		}
		if n.Token() != tc.token {
			t.Errorf("Parse(%q).Token() = %q, want %q", tc.in, n.Token(), tc.token)
		}
	}
}

func TestParseRejects(t *testing.T) {
	long := strings.Repeat("1", MaxTokenLength+1)
	cases := []string{
		"", " ", " 1", "1 ", "abc", "NaN", "nan", "Infinity", "-Infinity", "inf", "0x10", "1_000",
		"1,5", "--1", "+-1", "1e", "1e+", "e5", ".", "-", "+", "1.2.3", "1/0", "1/", "/2", "1/2/3",
		"1/-2", "1.5/2", "1e5/2", "1/2e3", "١٢", long, "1e401", "-1e401", "1e99999999999999999999",
		"1e-401", "1e308", "1e309", "1e-309", "1e-400", "1\n", "\t1", "1e5.5", "0b11", "1f",
	}
	for _, in := range cases {
		_, err := Parse(in)
		if code(err) != "INVALID_OPERAND" {
			t.Errorf("Parse(%q) error = %v, want INVALID_OPERAND", in, err)
		}
	}
	if _, err := Parse(strings.Repeat("1", MaxTokenLength)); err == nil || code(err) != "INVALID_OPERAND" {
		// 400 digits is accepted by length but is far above the range limit.
		t.Errorf("400 digits must be rejected as out of range, got %v", err)
	}
	if _, err := Parse("0." + strings.Repeat("0", 300) + "1"); err != nil {
		t.Errorf("1e-301 is in range: got %v", err)
	}
}

func TestParseRangeBoundaries(t *testing.T) {
	for _, s := range []string{"1e-308", "9.99999999e307", "-1e-308", "-9.99999999e307"} {
		if _, err := Parse(s); err != nil {
			t.Errorf("Parse(%q) must be in range: %v", s, err)
		}
	}
	for _, s := range []string{"1e308", "-1e308", "9.9e-309"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) must be out of range", s)
		}
	}
}

func TestParseNeverAllocatesHugeExponents(t *testing.T) {
	// A tiny test would hang or exhaust memory if the exponent reached big.Int.
	for _, s := range []string{"1e999999999", "1e-999999999", "9e99999999999999999999999"} {
		if _, err := Parse(s); code(err) != "INVALID_OPERAND" {
			t.Errorf("Parse(%q) = %v", s, err)
		}
	}
}

func TestParseLiteralErrorsAreOutOfRange(t *testing.T) {
	for _, s := range []string{"1e400", "1e-400", "1e999999999"} {
		if _, err := ParseLiteral(s); code(err) != "OUT_OF_RANGE" {
			t.Errorf("ParseLiteral(%q) = %v, want OUT_OF_RANGE", s, err)
		}
	}
}

// Every token the service produces must be accepted again as input and mean the
// same value, including values rounded by the precision guard.
func TestTokenRoundTrip(t *testing.T) {
	big1 := strings.Repeat("9", 150)
	values := []Number{
		Zero(), One(), FromInt(-7), FromFrac(1, 3), FromFrac(-22, 7), Pi(), E(),
		must(t, "1e307"), must(t, "-1e-308"), must(t, "123456789012345678901234567890123456789"),
		must(t, big1+"/"+big1[:149]+"8"),
	}
	// Values that trigger the guard: more than 512 bits in numerator or denominator.
	huge := new(big.Int).Lsh(big.NewInt(1), 700)
	huge.Add(huge, big.NewInt(12345))
	other := new(big.Int).Lsh(big.NewInt(3), 650)
	other.Add(other, big.NewInt(7))
	for _, r := range []*big.Rat{
		new(big.Rat).SetFrac(huge, other),
		new(big.Rat).SetFrac(other, huge),
		new(big.Rat).SetInt(huge),
		new(big.Rat).SetFrac(big.NewInt(1), huge),
		new(big.Rat).SetFrac(huge, big.NewInt(3)),
		new(big.Rat).SetFrac(new(big.Int).Neg(huge), other),
	} {
		n, err := fromRat(r)
		if err != nil {
			continue
		}
		values = append(values, n)
	}
	// Results of real computation, which exercise the guard through Mul and Pow.
	for _, expr := range []struct {
		a, b string
		op   func(a, b Number) (Number, error)
	}{
		{"123456789.123456789", "987654321.987654321", Mul},
		{"1/3", "7/11", Div},
		{"3", "500", Pow},
		{"7/3", "300", Pow},
		{"1.0000000000000000000000000000000001", "1000", Pow},
		{"1e300", "1.5", Mul},
		{"1e-300", "1.5", Mul},
		{"1e-300", "3", Div},
		{"12345678901234567890", "1e280", Mul},
	} {
		n, err := expr.op(must(t, expr.a), must(t, expr.b))
		if err != nil {
			t.Fatalf("%s op %s: %v", expr.a, expr.b, err)
		}
		values = append(values, n)
	}
	for _, v := range values {
		tok := v.Token()
		if len(tok) > MaxTokenLength {
			t.Errorf("token of %s... has %d characters, over the %d limit", tok[:20], len(tok), MaxTokenLength)
		}
		back, err := Parse(tok)
		if err != nil {
			t.Errorf("Parse(Token(x)) failed for %.60s: %v", tok, err)
			continue
		}
		if !back.Equal(v) {
			t.Errorf("Parse(Token(x)) != x for %.60s", tok)
		}
		if back.Token() != tok {
			t.Errorf("token not stable for %.60s", tok)
		}
	}
}

func TestGuardRoundsToThirtyFourDigits(t *testing.T) {
	// 1/3 as a ratio of two 600-bit numbers equals 1/3 closely but not exactly.
	three := new(big.Int).Lsh(big.NewInt(1), 600)
	num := new(big.Int).Set(three)
	den := new(big.Int).Mul(three, big.NewInt(3))
	den.Add(den, big.NewInt(1))
	n, err := fromRat(new(big.Rat).SetFrac(num, den))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := n.Token(), "3333333333333333333333333333333333/10000000000000000000000000000000000"; got != want {
		t.Errorf("guarded value = %s, want %s", got, want)
	}
	// Within 512 bits nothing is rounded.
	exact := must(t, "1/3")
	if exact.Token() != "1/3" {
		t.Errorf("small values must stay exact")
	}
}

func TestGuardKeepsExactResultsExact(t *testing.T) {
	a := must(t, "1/3")
	for i := 0; i < 40; i++ { // ratios stay small, so 1/3 * 3 is exact however often it repeats
		p := ok(t)(Mul(a, FromInt(3)))
		if p.Token() != "1" {
			t.Fatalf("1/3*3 = %s", p.Token())
		}
	}
}

func TestRangeErrors(t *testing.T) {
	if _, err := Mul(must(t, "1e200"), must(t, "1e200")); code(err) != "OUT_OF_RANGE" {
		t.Errorf("1e200*1e200: %v", err)
	}
	if _, err := Div(must(t, "1e-200"), must(t, "1e200")); code(err) != "OUT_OF_RANGE" {
		t.Errorf("1e-200/1e200: %v", err)
	}
	if _, err := Div(One(), Zero()); code(err) != "DIVISION_BY_ZERO" {
		t.Errorf("1/0: %v", err)
	}
	if n, err := Sub(One(), One()); err != nil || n.Sign() != 0 {
		t.Errorf("1-1 = %v, %v", n, err)
	}
	if n, err := Mul(Zero(), must(t, "1e300")); err != nil || n.Sign() != 0 {
		t.Errorf("0*1e300 = %v, %v", n, err)
	}
}

func TestZeroValueIsZero(t *testing.T) {
	var n Number
	if n.Sign() != 0 || n.Token() != "0" || n.Display() != "0" || !n.Equal(Zero()) {
		t.Errorf("zero value is not 0: %v", n)
	}
}

func TestExactPowers(t *testing.T) {
	cases := []struct{ x, y, want string }{
		{"2", "10", "1024"},
		{"2", "-2", "1/4"},
		{"-2", "3", "-8"},
		{"-2", "4", "16"},
		{"1/2", "3", "1/8"},
		{"8", "1/3", "2"},
		{"27", "2/3", "9"},
		{"4", "0.5", "2"},
		{"4", "-0.5", "1/2"},
		{"9/4", "1/2", "3/2"},
		{"-8", "1/3", "-2"},
		{"-8", "2/3", "4"},
		{"-27", "-1/3", "-1/3"},
		{"1/8", "-1/3", "2"},
		{"0.25", "1.5", "1/8"},
		{"1024", "1/10", "2"},
		{"2", "0", "1"},
		{"0", "0", "1"},
		{"0", "5", "0"},
		{"0", "1/2", "0"},
		{"-5", "0", "1"},
		{"10", "-3", "1/1000"},
		{"3", "1000", ""}, // 3^1000 is beyond the range
	}
	for _, tc := range cases {
		got, err := Pow(must(t, tc.x), must(t, tc.y))
		if tc.want == "" {
			if code(err) != "OUT_OF_RANGE" {
				t.Errorf("%s^%s: %v, want OUT_OF_RANGE", tc.x, tc.y, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s^%s: %v", tc.x, tc.y, err)
			continue
		}
		if got.Token() != tc.want {
			t.Errorf("%s^%s = %s, want %s", tc.x, tc.y, got.Token(), tc.want)
		}
	}
}

func TestPowErrors(t *testing.T) {
	cases := []struct{ x, y, code string }{
		{"0", "-1", "DIVISION_BY_ZERO"},
		{"0", "-0.5", "DIVISION_BY_ZERO"},
		{"-8", "0.5", "DOMAIN_ERROR"},
		{"-8", "1/4", "DOMAIN_ERROR"},
		{"-1", "0.25", "DOMAIN_ERROR"},
		{"10", "308", "OUT_OF_RANGE"},
		{"10", "400", "OUT_OF_RANGE"},
		{"10", "-400", "OUT_OF_RANGE"},
		{"10", "100000000000000000000", "OUT_OF_RANGE"},
		{"0.1", "100000000000000000000", "OUT_OF_RANGE"},
		{"2", "1.5e3", "OUT_OF_RANGE"},
	}
	for _, tc := range cases {
		if _, err := Pow(must(t, tc.x), must(t, tc.y)); code(err) != tc.code {
			t.Errorf("%s^%s: %v, want %s", tc.x, tc.y, err, tc.code)
		}
	}
}

func TestPowLargeExponentsStayInRangeWhenTheyCan(t *testing.T) {
	got := ok(t)(Pow(One(), must(t, "100000000000000000000000")))
	if got.Token() != "1" {
		t.Errorf("1^huge = %s", got.Token())
	}
	got = ok(t)(Pow(FromInt(-1), must(t, "100000000000000000000001")))
	if got.Token() != "-1" {
		t.Errorf("(-1)^odd huge = %s", got.Token())
	}
	// Exponents above 1000 are approximate (float64), but within float accuracy.
	got = ok(t)(Pow(must(t, "1.0000001"), FromInt(1000000)))
	if math.Abs(got.float()/1.1051709125497934-1) > 1e-9 {
		t.Errorf("1.0000001^1e6 = %s", got.Display())
	}
	// Up to 1000 the power is exact, so all 15 displayed digits are right.
	got = ok(t)(Pow(must(t, "1.0000001"), FromInt(1000)))
	if got.Display() != "1.00010000499517" {
		t.Errorf("1.0000001^1000 = %s", got.Display())
	}
	got = ok(t)(Pow(must(t, "1.0001"), FromInt(1000)))
	if got.Display() != "1.10516539260323" {
		t.Errorf("1.0001^1000 = %s", got.Display())
	}
}

// A base with a large numerator and denominator is computed approximately
// rather than spending real time on a huge exact power.
func TestPowOfLargeFractionIsBounded(t *testing.T) {
	base := must(t, "12345678901234567890123456789/12345678901234567890123456788")
	got := ok(t)(Pow(base, FromInt(1000)))
	if got.Sign() <= 0 || got.Display() == "" {
		t.Errorf("unexpected %v", got)
	}
	if want := math.Exp(1000 * math.Log1p(1/12345678901234567890123456788.0)); math.Abs(got.float()-want) > 1e-12 {
		t.Errorf("got %v want about %v", got.float(), want)
	}
}

func TestRoots(t *testing.T) {
	exact := []struct {
		f    func(Number) (Number, error)
		in   string
		want string
	}{
		{Sqrt, "0", "0"},
		{Sqrt, "1", "1"},
		{Sqrt, "4", "2"},
		{Sqrt, "0.25", "1/2"},
		{Sqrt, "2.25", "3/2"},
		{Sqrt, "1e300", "1" + strings.Repeat("0", 150)},
		{Cbrt, "27", "3"},
		{Cbrt, "-27", "-3"},
		{Cbrt, "0.125", "1/2"},
		{Cbrt, "-1/27", "-1/3"},
		{Cbrt, "0", "0"},
	}
	for _, tc := range exact {
		got, err := tc.f(must(t, tc.in))
		if err != nil || got.Token() != tc.want {
			t.Errorf("root(%s) = %v, %v; want %s", tc.in, got, err, tc.want)
		}
	}
	if got := ok(t)(Sqrt(FromInt(2))); got.Display() != "1.4142135623731" || got.Token() == "" {
		t.Errorf("sqrt(2) = %s", got.Display())
	}
	if got := ok(t)(Cbrt(FromInt(-2))); got.Display() != "-1.25992104989487" {
		t.Errorf("cbrt(-2) = %s", got.Display())
	}
	if _, err := Sqrt(FromInt(-1)); code(err) != "DOMAIN_ERROR" {
		t.Errorf("sqrt(-1): %v", err)
	}
	// sqrt(2)^2 differs from 2 by the float64 error, which is not hidden or snapped.
	s := ok(t)(Sqrt(FromInt(2)))
	sq := ok(t)(Mul(s, s))
	diff := ok(t)(Sub(sq, FromInt(2)))
	if diff.Sign() == 0 {
		t.Errorf("sqrt(2)^2 must not be snapped to 2")
	}
	if sq.Display() != "2" {
		t.Errorf("sqrt(2)^2 displays %s, want 2 after display rounding", sq.Display())
	}
}

func TestIroot(t *testing.T) {
	for k := 2; k <= 64; k++ {
		for _, base := range []int64{2, 3, 7, 10, 1000003} {
			n := new(big.Int).Exp(big.NewInt(base), big.NewInt(int64(k)), nil)
			r, ok := iroot(n, k)
			if !ok || r.Cmp(big.NewInt(base)) != 0 {
				t.Fatalf("iroot(%d^%d, %d) = %v, %v", base, k, k, r, ok)
			}
			n.Add(n, big.NewInt(1))
			if r, ok = iroot(n, k); ok || r.Cmp(big.NewInt(base)) != 0 {
				t.Fatalf("iroot(%d^%d+1, %d) = %v, %v; want floor root, inexact", base, k, k, r, ok)
			}
			n.Sub(n, big.NewInt(2))
			if r, ok = iroot(n, k); ok || r.Cmp(big.NewInt(base-1)) != 0 {
				t.Fatalf("iroot(%d^%d-1, %d) = %v, %v; want %d, inexact", base, k, k, r, ok, base-1)
			}
		}
	}
}

func TestLogarithms(t *testing.T) {
	cases := []struct{ x, base, want string }{
		{"1000", "10", "3"},
		{"0.001", "10", "-3"},
		{"1", "10", "0"},
		{"1", "7", "0"},
		{"10", "10", "1"},
		{"8", "2", "3"},
		{"81", "3", "4"},
		{"5", "5", "1"},
		{"1/8", "2", "-3"},
		{"8", "1/2", "-3"},
		{"9/4", "3/2", "2"},
		{"1e300", "10", "300"},
		{"1e-300", "10", "-300"},
		{"0.0001", "0.1", "4"},
		{"1024", "2", "10"},
		{"1/1024", "2", "-10"},
	}
	for _, tc := range cases {
		got, err := Log(must(t, tc.x), must(t, tc.base))
		if err != nil || got.Token() != tc.want {
			t.Errorf("log(%s, %s) = %v, %v; want exactly %s", tc.x, tc.base, got, err, tc.want)
		}
	}
	// Near misses are not integers: nothing is snapped.
	for _, tc := range []struct{ x, base string }{
		{"1000.0000000000001", "10"},
		{"999.9999999999999", "10"},
		{"8.000000000000001", "2"},
		{"1.0000000000000001", "10"},
	} {
		got, err := Log(must(t, tc.x), must(t, tc.base))
		if err != nil {
			t.Fatal(err)
		}
		if got.IsInt() {
			t.Errorf("log(%s,%s) = %s snapped to an integer", tc.x, tc.base, got.Token())
		}
	}
	if got := ok(t)(Log(FromInt(2), FromInt(8))); got.Display() != "0.333333333333333" {
		t.Errorf("log(2,8) = %s", got.Display())
	}
	if got := ok(t)(Ln(FromInt(2))); got.Display() != "0.693147180559945" {
		t.Errorf("ln(2) = %s", got.Display())
	}
	if got := ok(t)(Ln(One())); got.Token() != "0" {
		t.Errorf("ln(1) = %s", got.Token())
	}
	if got := ok(t)(Log10(FromInt(1000))); got.Token() != "3" {
		t.Errorf("log10(1000) = %s", got.Token())
	}
	if got := ok(t)(Log2(FromInt(8))); got.Token() != "3" {
		t.Errorf("log2(8) = %s", got.Token())
	}
}

func TestLogErrors(t *testing.T) {
	for _, tc := range []struct{ x, base string }{
		{"8", "1"}, {"8", "0"}, {"8", "-2"}, {"-8", "2"}, {"0", "2"}, {"0", "0"},
	} {
		if _, err := Log(must(t, tc.x), must(t, tc.base)); code(err) != "DOMAIN_ERROR" {
			t.Errorf("log(%s,%s): %v", tc.x, tc.base, err)
		}
	}
	for _, x := range []string{"0", "-1"} {
		if _, err := Ln(must(t, x)); code(err) != "DOMAIN_ERROR" {
			t.Errorf("ln(%s): %v", x, err)
		}
	}
}

func TestExp(t *testing.T) {
	if got := ok(t)(Exp(Zero())); got.Token() != "1" {
		t.Errorf("exp(0) = %s", got.Token())
	}
	if got := ok(t)(Exp(One())); got.Display() != "2.71828182845905" {
		t.Errorf("exp(1) = %s", got.Display())
	}
	if _, err := Exp(FromInt(710)); code(err) != "OUT_OF_RANGE" {
		t.Errorf("exp(710): %v", err)
	}
	if _, err := Exp(FromInt(-800)); code(err) != "OUT_OF_RANGE" {
		t.Errorf("exp(-800): %v", err)
	}
}

func TestFactorial(t *testing.T) {
	cases := map[string]string{"0": "1", "1": "1", "5": "120", "10": "3628800", "20": "2432902008176640000"}
	for in, want := range cases {
		if got := ok(t)(Factorial(must(t, in))); got.Token() != want {
			t.Errorf("%s! = %s, want %s", in, got.Token(), want)
		}
	}
	// 170! exceeds 512 bits, so the guard rounds it to 34 significant digits.
	f170 := ok(t)(Factorial(FromInt(170)))
	if f170.Display() != "7.257415615308e+306" {
		t.Errorf("170! = %s", f170.Display())
	}
	for in, c := range map[string]string{"-1": "DOMAIN_ERROR", "3.5": "DOMAIN_ERROR", "1/2": "DOMAIN_ERROR", "171": "OUT_OF_RANGE", "1e300": "OUT_OF_RANGE"} {
		if _, err := Factorial(must(t, in)); code(err) != c {
			t.Errorf("%s!: %v, want %s", in, err, c)
		}
	}
}

func TestConstants(t *testing.T) {
	if got := Pi().Display(); got != "3.14159265358979" {
		t.Errorf("pi = %s", got)
	}
	if got := E().Display(); got != "2.71828182845905" {
		t.Errorf("e = %s", got)
	}
	// pi at 34 significant digits equals the high-precision pi rounded to 34 digits.
	hp, _ := piHigh().Rat(nil)
	if got := roundSignificant(hp, GuardDigits); got.Cmp(Pi().rat()) != 0 {
		t.Errorf("pi constant %s differs from the computed value", piDecimal)
	}
	f, _ := piHigh().Float64()
	if f != math.Pi {
		t.Errorf("high precision pi = %v, want %v", f, math.Pi)
	}
	// Spot check digits 330 to 340 of pi (published value ...).
	s := piHigh().Text('f', 120)
	if !strings.HasPrefix(s, "3.141592653589793238462643383279502884197169399375105820974944592307816406286208998628034825342117067") {
		t.Errorf("computed pi digits wrong: %s", s[:80])
	}
}

func TestFromFloat(t *testing.T) {
	cases := []struct {
		f    float64
		want string
	}{
		{0.1, "1/10"},
		{0.5, "1/2"},
		{1e21, "1" + strings.Repeat("0", 21)},
		{math.Copysign(0, -1), "0"},
		{1.4142135623730951, "14142135623730951/10000000000000000"},
	}
	for _, tc := range cases {
		got, err := fromFloat(tc.f, false)
		if err != nil || got.Token() != tc.want {
			t.Errorf("fromFloat(%v) = %v, %v; want %s", tc.f, got, err, tc.want)
		}
	}
	if _, err := fromFloat(math.NaN(), false); code(err) != "DOMAIN_ERROR" {
		t.Errorf("NaN: %v", err)
	}
	if _, err := fromFloat(math.Inf(1), false); code(err) != "OUT_OF_RANGE" {
		t.Errorf("Inf: %v", err)
	}
	if _, err := fromFloat(0, true); code(err) != "OUT_OF_RANGE" {
		t.Errorf("underflow: %v", err)
	}
	if _, err := fromFloat(1e-320, false); code(err) != "OUT_OF_RANGE" {
		t.Errorf("subnormal: %v", err)
	}
}

func TestHelpers(t *testing.T) {
	if Neg(FromInt(3)).Token() != "-3" || Abs(FromInt(-3)).Token() != "3" {
		t.Errorf("Neg or Abs")
	}
	if FromInt(3).String() != "3" || !FromInt(3).IsInt() || FromFrac(1, 2).IsInt() {
		t.Errorf("String or IsInt")
	}
	if FromInt(2).Cmp(FromInt(3)) >= 0 {
		t.Errorf("Cmp")
	}
}
