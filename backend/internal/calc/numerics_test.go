package calc

import (
	"math/big"
	"strings"
	"testing"
)

// Regression tests for operands that float64 cannot hold. Each reference value
// was computed independently with 90-digit decimal arithmetic and is quoted to
// 34 significant digits.

// relErr returns |got - want| / |want| as a float for a quick bound check.
func relErr(t *testing.T, got Number, want string) float64 {
	t.Helper()
	w := must(t, want)
	diff := new(big.Rat).Sub(got.rat(), w.rat())
	diff.Abs(diff)
	diff.Quo(diff, new(big.Rat).Abs(w.rat()))
	f, _ := diff.Float64()
	return f
}

// highPrecision functions keep 34 digits: allow the 0.5 ulp of that rounding.
const tightRelErr = 1e-32

func TestLnKeepsDigitsNearOne(t *testing.T) {
	cases := []struct{ x, want string }{
		{"1.00000000000000000001", "9.99999999999999999995e-21"},
		{"0.99999999999999999999", "-1.000000000000000000005e-20"},
		{"1.001", "0.0009995003330835331668093989205350115"},
		{"2", "0.6931471805599453094172321214581766"},
		{"0.5", "-0.6931471805599453094172321214581766"},
		{"10", "2.302585092994045684017991454684364"},
		{"123.456", "4.815884817283263883109232105166526"},
		{"1e300", "690.7755278982137052053974364053093"},
		{"1e-300", "-690.7755278982137052053974364053093"},
	}
	for _, tc := range cases {
		got, err := Ln(must(t, tc.x))
		if err != nil {
			t.Fatalf("ln(%s): %v", tc.x, err)
		}
		if e := relErr(t, got, tc.want); e > tightRelErr {
			t.Errorf("ln(%s) = %s, relative error %g against %s", tc.x, got.Token(), e, tc.want)
		}
	}
	got := ok(t)(Ln(must(t, "1.00000000000000000001")))
	if got.Display() != "1e-20" {
		t.Errorf("ln(1+1e-20) displays %q, want 1e-20", got.Display())
	}
}

// ln(1 + d) must follow its Taylor series d - d^2/2 + d^3/3 - ... for every d.
// The series is summed in exact rational arithmetic, so this is an oracle that
// shares no code with the implementation.
func TestLnMatchesTaylorSeriesNearOne(t *testing.T) {
	for _, ds := range []string{"1e-3", "-1e-3", "1e-7", "1e-12", "-1e-12", "1e-20", "-1e-20", "1e-40", "3e-60", "-7e-100"} {
		d := must(t, ds)
		want := new(big.Rat)
		power := new(big.Rat).SetInt64(1)
		for n := int64(1); n <= 20; n++ {
			power.Mul(power, d.rat())
			term := new(big.Rat).Quo(power, new(big.Rat).SetInt64(n))
			if n%2 == 0 {
				term.Neg(term)
			}
			want.Add(want, term)
		}
		x, err := Add(One(), d)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Ln(x)
		if err != nil {
			t.Fatalf("ln(1%+s): %v", ds, err)
		}
		diff := new(big.Rat).Sub(got.rat(), want)
		diff.Abs(diff)
		diff.Quo(diff, new(big.Rat).Abs(want))
		if f, _ := diff.Float64(); f > tightRelErr {
			t.Errorf("ln(1%+s) = %s, relative error %g", ds, got.Token(), f)
		}
	}
}

func TestLogKeepsDigitsNearOne(t *testing.T) {
	got, err := Log(FromInt(2), must(t, "1.00000000000000000001"))
	if err != nil {
		t.Fatalf("log(2, 1+1e-20): %v", err)
	}
	if e := relErr(t, got, "69314718055994530942.06978573609763"); e > tightRelErr {
		t.Errorf("log(2, 1+1e-20) = %s, relative error %g", got.Token(), e)
	}
	if got.Display() != "69314718055994500000" {
		t.Errorf("log(2, 1+1e-20) displays %q", got.Display())
	}
	// A near miss of an integer logarithm is not the integer, even when it is
	// closer than a float64 can tell.
	near, err := Log(must(t, "1000.0000000000001"), FromInt(10))
	if err != nil {
		t.Fatal(err)
	}
	if near.IsInt() {
		t.Errorf("log(1000.0000000000001, 10) = %s must not be an integer", near.Token())
	}
	if e := relErr(t, near, "3.000000000000000043429448190325181"); e > tightRelErr {
		t.Errorf("log(1000.0000000000001, 10) = %s, relative error %g", near.Token(), e)
	}
	// Both operands near one: the quotient of two tiny logarithms.
	q := ok(t)(Log(must(t, "1.0000000000000000002"), must(t, "1.0000000000000000001")))
	if e := relErr(t, q, "2"); e > 1e-18 {
		t.Errorf("log(1+2e-19, 1+1e-19) = %s, want about 2", q.Display())
	}
}

func TestPowKeepsDigitsNearOne(t *testing.T) {
	cases := []struct{ x, y, want string }{
		{"1.00000000000000000001", "1e20", "2.718281828459045235346696062210367"},
		{"1.0000000001", "1e10", "2.718281828323131143949794001297229"},
		{"0.999999999999999", "1e15", "0.3678794411714421376558031844402234"},
		{"0.99999999999999999999", "1e20", "0.3678794411714423215936843729556037"},
		{"1.000001", "1000000.5", "2.718281828459271758619469119393438"},
		{"0.5", "0.5", "0.707106781186547524400844362104849"},
		{"2", "-0.5", "0.707106781186547524400844362104849"},
		{"7", "1/7", "1.320469247756123791809327331500263"},
		{"1/3", "1/3", "0.6933612743506347048433522747859618"},
		{"1.5", "1500.5", "1.678549732064284591563489124465814e264"},
		{"10", "-0.3", "0.5011872336272722850015541868849458"},
		{"2", "0.1", "1.071773462536293164213006325023342"},
		{"-2", "1001", "-2.143017214372534641896850098120004e301"},
	}
	for _, tc := range cases {
		got, err := Pow(must(t, tc.x), must(t, tc.y))
		if err != nil {
			t.Fatalf("%s^%s: %v", tc.x, tc.y, err)
		}
		if e := relErr(t, got, tc.want); e > tightRelErr {
			t.Errorf("%s^%s = %s, relative error %g against %s", tc.x, tc.y, got.Token(), e, tc.want)
		}
	}
	got := ok(t)(Pow(must(t, "1.00000000000000000001"), must(t, "1e20")))
	if got.Display() != "2.71828182845905" {
		t.Errorf("(1+1e-20)^1e20 displays %q, want 2.71828182845905", got.Display())
	}
}

func TestPowStaysExactWhereItIsExact(t *testing.T) {
	// The high-precision path only serves results that have no exact form.
	for _, tc := range []struct{ x, y, want string }{
		{"8", "1/3", "2"},
		{"1/8", "-1/3", "2"},
		{"2", "10", "1024"},
		{"1.00000000000000000001", "0", "1"},
		{"1", "1e20", "1"},
		{"1", "0.5", "1"},
	} {
		got, err := Pow(must(t, tc.x), must(t, tc.y))
		if err != nil || got.Token() != tc.want {
			t.Errorf("%s^%s = %v, %v; want exactly %s", tc.x, tc.y, got, err, tc.want)
		}
	}
}

func TestPowAndExpRangeEdges(t *testing.T) {
	for _, tc := range []struct{ x, y string }{
		{"10", "1e10"},
		{"0.1", "1e10"},
		{"1.1", "1e10"},
		{"-3", "1e10"},
		{"10", "309"},
	} {
		if _, err := Pow(must(t, tc.x), must(t, tc.y)); code(err) != "OUT_OF_RANGE" {
			t.Errorf("%s^%s: %v, want OUT_OF_RANGE", tc.x, tc.y, err)
		}
	}
	cases := []struct{ x, want string }{
		{"1", "2.718281828459045235360287471352662"},
		{"-1", "0.3678794411714423215955237701614609"},
		{"10", "22026.46579480671651695790064528424"},
		{"-10", "0.00004539992976248485153559151556055061"},
		{"0.5", "1.648721270700128146848650787814164"},
		{"709", "8.218407461554972189241372386597816e307"},
		{"-709", "1.21678075062342306551643467034872e-308"},
		{"1e-20", "1.00000000000000000001"},
		{"300", "1.942426395241255936584208836017699e130"},
	}
	for _, tc := range cases {
		got, err := Exp(must(t, tc.x))
		if err != nil {
			t.Fatalf("exp(%s): %v", tc.x, err)
		}
		if e := relErr(t, got, tc.want); e > tightRelErr {
			t.Errorf("exp(%s) = %s, relative error %g", tc.x, got.Token(), e)
		}
	}
	for _, x := range []string{"710", "1e10", "-710", "-1e10", "1e300"} {
		if _, err := Exp(must(t, x)); code(err) != "OUT_OF_RANGE" {
			t.Errorf("exp(%s): %v, want OUT_OF_RANGE", x, err)
		}
	}
}

// exp and ln undo each other to the full 34 digits across the whole range.
func TestExpLnRoundTrip(t *testing.T) {
	for _, xs := range []string{"1e-300", "1e-20", "0.001", "0.7", "1.0000000001", "1.5", "2", "3", "97", "1e10", "1e100", "1e300"} {
		x := must(t, xs)
		l := ok(t)(Ln(x))
		back, err := Exp(l)
		if err != nil {
			t.Fatalf("exp(ln(%s)): %v", xs, err)
		}
		// ln is rounded to 34 digits, so the round trip keeps about 34 minus
		// the digits of |ln x| (at most 3) significant digits.
		if e := relErr(t, back, xs); e > 1e-29 {
			t.Errorf("exp(ln(%s)) = %s, relative error %g", xs, back.Display(), e)
		}
	}
}

func TestInverseTrigKeepsDigitsNearTheDomainEdge(t *testing.T) {
	x := must(t, "0.99999999999999999999") // 1 - 1e-20
	acos := ok2(t)(Acos(x, Radians))
	if e := relErrAngle(t, acos, "1.414213562373095048802867235511676e-10"); e > 1e-15 {
		t.Errorf("acos(1-1e-20) = %s, relative error %g", acos.Value.Display(), e)
	}
	asin := ok2(t)(Asin(x, Radians))
	if e := relErrAngle(t, asin, "1.570796326653475262994012186759465"); e > 1e-15 {
		t.Errorf("asin(1-1e-20) = %s, relative error %g", asin.Value.Display(), e)
	}
	acosDeg := ok2(t)(Acos(x, Degrees))
	if e := relErrAngle(t, acosDeg, "8.102846845413954626003545091431844e-9"); e > 1e-15 {
		t.Errorf("acos(1-1e-20) degrees = %s, relative error %g", acosDeg.Value.Display(), e)
	}
	asinDeg := ok2(t)(Asin(x, Degrees))
	if e := relErrAngle(t, asinDeg, "89.99999999189715315458604537399645"); e > 1e-15 {
		t.Errorf("asin(1-1e-20) degrees = %s, relative error %g", asinDeg.Value.Display(), e)
	}
	// The exact table entries are untouched and the ordinary range is unchanged.
	for _, tc := range []struct {
		f    func(Number, AngleUnit) (Angle, error)
		x    string
		want string
	}{
		{Asin, "0.5", "30"}, {Asin, "1", "90"}, {Acos, "0.5", "60"}, {Acos, "-1", "180"},
		{Asin, "0.3", "17.4576031237221"}, {Acos, "0.3", "72.5423968762779"},
		{Asin, "-0.9", "-64.1580672368329"}, {Acos, "0.9", "25.8419327631671"},
	} {
		got := ok2(t)(tc.f(must(t, tc.x), Degrees))
		if got.Value.Display() != tc.want {
			t.Errorf("inverse(%s) = %s degrees, want %s", tc.x, got.Value.Display(), tc.want)
		}
	}
}

func ok2(t *testing.T) func(Angle, error) Angle {
	t.Helper()
	return func(a Angle, err error) Angle {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
}

func relErrAngle(t *testing.T, a Angle, want string) float64 {
	t.Helper()
	return relErr(t, a.Value, want)
}

// The 34-digit results survive the wire: every token parses back unchanged.
func TestHighPrecisionResultsRoundTripThroughTokens(t *testing.T) {
	for _, n := range []Number{
		ok(t)(Ln(must(t, "1.00000000000000000001"))),
		ok(t)(Exp(must(t, "-709"))),
		ok(t)(Pow(must(t, "1.5"), must(t, "1500.5"))),
		ok(t)(Log(FromInt(2), must(t, "1.00000000000000000001"))),
	} {
		back, err := Parse(n.Token())
		if err != nil || !back.Equal(n) {
			t.Errorf("Parse(Token(%s)) = %v, %v", n.Display(), back, err)
		}
		if len(strings.TrimLeft(n.Token(), "-")) > MaxTokenLength {
			t.Errorf("token for %s is too long", n.Display())
		}
	}
}

// Worst realistic operand sizes: a 500-bit rational through ln and a real power.
// Run with go test -bench Numerics ./internal/calc to see the cost.
func BenchmarkNumericsLnLargeRational(b *testing.B) {
	x := Number{r: new(big.Rat).SetFrac(
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 500), big.NewInt(3)),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 499), big.NewInt(1)))}
	for b.Loop() {
		if _, err := Ln(x); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNumericsPowReal(b *testing.B) {
	x, y := FromFrac(1000000001, 1000000000), FromInt(1000000000)
	for b.Loop() {
		if _, err := Pow(x, y); err != nil {
			b.Fatal(err)
		}
	}
}
