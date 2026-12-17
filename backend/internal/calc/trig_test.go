package calc

import (
	"math"
	"testing"
)

func deg(v string, t *testing.T) Angle { return Angle{Value: must(t, v), Unit: Degrees} }
func rad(v string, t *testing.T) Angle { return Angle{Value: must(t, v), Unit: Radians} }
func piRad(v string, t *testing.T) Angle {
	return Angle{Value: must(t, v), Unit: PiRadians}
}

func TestExactTrigAtSpecialAngles(t *testing.T) {
	type row struct {
		angle         Angle
		sin, cos, tan string // exact tokens, "" for irrational, "undef" for undefined tan
	}
	rows := []row{
		{deg("0", t), "0", "1", "0"},
		{deg("30", t), "1/2", "", ""},
		{deg("45", t), "", "", "1"},
		{deg("60", t), "", "1/2", ""},
		{deg("90", t), "1", "0", "undef"},
		{deg("120", t), "", "-1/2", ""},
		{deg("135", t), "", "", "-1"},
		{deg("150", t), "1/2", "", ""},
		{deg("180", t), "0", "-1", "0"},
		{deg("210", t), "-1/2", "", ""},
		{deg("225", t), "", "", "1"},
		{deg("240", t), "", "-1/2", ""},
		{deg("270", t), "-1", "0", "undef"},
		{deg("300", t), "", "1/2", ""},
		{deg("315", t), "", "", "-1"},
		{deg("330", t), "-1/2", "", ""},
		{deg("360", t), "0", "1", "0"},
		{deg("-30", t), "-1/2", "", ""},
		{deg("-90", t), "-1", "0", "undef"},
		{deg("-270", t), "1", "0", "undef"},
		{deg("720", t), "0", "1", "0"},
		{deg("360000000000000000", t), "0", "1", "0"},
		{deg("360000000000000030", t), "1/2", "", ""},
		{deg("450", t), "1", "0", "undef"},
		{deg("1/2", t), "", "", ""},
		{piRad("0", t), "0", "1", "0"},
		{piRad("1/6", t), "1/2", "", ""},
		{piRad("1/4", t), "", "", "1"},
		{piRad("1/3", t), "", "1/2", ""},
		{piRad("1/2", t), "1", "0", "undef"},
		{piRad("1", t), "0", "-1", "0"},
		{piRad("3/2", t), "-1", "0", "undef"},
		{piRad("2", t), "0", "1", "0"},
		{piRad("-1/2", t), "-1", "0", "undef"},
		{piRad("100", t), "0", "1", "0"},
		{piRad("5/6", t), "1/2", "", ""},
		{rad("0", t), "0", "1", "0"},
	}
	check := func(name string, f func(Angle) (Number, error), a Angle, want string) {
		t.Helper()
		got, err := f(a)
		switch want {
		case "undef":
			if code(err) != "DOMAIN_ERROR" {
				t.Errorf("%s(%s,%d) = %v, %v; want DOMAIN_ERROR", name, a.Value.Token(), a.Unit, got, err)
			}
		case "":
			if err != nil {
				t.Errorf("%s(%s,%d): %v", name, a.Value.Token(), a.Unit, err)
			}
			if got.IsInt() && (got.Equal(Zero()) || got.Equal(One()) || got.Equal(FromInt(-1))) {
				t.Errorf("%s(%s,%d) = %s, expected an irrational value", name, a.Value.Token(), a.Unit, got.Token())
			}
		default:
			if err != nil || got.Token() != want {
				t.Errorf("%s(%s,%d) = %v, %v; want %s", name, a.Value.Token(), a.Unit, got, err, want)
			}
		}
	}
	for _, r := range rows {
		check("sin", Sin, r.angle, r.sin)
		check("cos", Cos, r.angle, r.cos)
		check("tan", Tan, r.angle, r.tan)
	}
}

func TestTrigIrrationalValues(t *testing.T) {
	cases := []struct {
		f     func(Angle) (Number, error)
		angle Angle
		want  string
	}{
		{Sin, deg("45", t), "0.707106781186548"},
		{Cos, deg("45", t), "0.707106781186548"},
		{Sin, deg("60", t), "0.866025403784439"},
		{Cos, deg("30", t), "0.866025403784439"},
		{Tan, deg("60", t), "1.73205080756888"},
		{Tan, deg("30", t), "0.577350269189626"},
		{Sin, deg("89.999999", t), "1"},
		{Cos, deg("89.999999", t), "1.74532925199433e-8"},
		{Sin, rad("1", t), "0.841470984807897"},
		{Cos, rad("1", t), "0.54030230586814"},
		{Tan, rad("1", t), "1.5574077246549"},
		{Sin, rad("-1", t), "-0.841470984807897"},
		// Large angles need a long pi in the reduction (values from a 120-digit reference).
		{Sin, rad("1e22", t), "-0.852200849767189"},
		{Cos, rad("1e22", t), "0.523214785395139"},
		{Sin, rad("1e15", t), "0.858272793170236"},
		{Cos, rad("1e15", t), "-0.51319373778697"},
		{Sin, rad("123456.789", t), "-0.998664082343447"},
		{Cos, rad("123456.789", t), "0.0516725327143998"},
		{Sin, rad("-1e10", t), "0.487506025087511"},
		{Cos, rad("-1e10", t), "0.873119622676856"},
		// A plain number near pi is not special: its sine is the true tiny value.
		{Sin, rad("3.141592653589793", t), "2.3846264338328e-16"},
		{Cos, rad("3.141592653589793", t), "-1"},
		{Cos, rad("1.5707963267948966", t), "1.92313216916398e-17"},
		{Sin, rad("1.5707963267948966", t), "1"},
		{Sin, Angle{Value: Pi(), Unit: Radians}, "-1.15802830600625e-34"},
	}
	for _, tc := range cases {
		got, err := tc.f(tc.angle)
		if err != nil {
			t.Errorf("%v: %v", tc.angle.Value.Token(), err)
			continue
		}
		if got.Display() != tc.want {
			t.Errorf("trig(%s, unit %d) = %s, want %s", tc.angle.Value.Display(), tc.angle.Unit, got.Display(), tc.want)
		}
	}
}

func TestTanLargeAngleNearPole(t *testing.T) {
	// 1.5707963267948966 is within 2e-17 of pi/2: tan is huge, not undefined.
	got, err := Tan(rad("1.5707963267948966", t))
	if err != nil {
		t.Fatal(err)
	}
	if got.Display() != "51998506188720300" {
		t.Errorf("tan near pi/2 = %s", got.Display())
	}
}

// Shifting an exact angle by a full turn changes nothing, bit for bit.
func TestTurnInvariance(t *testing.T) {
	for d := int64(-720); d <= 720; d += 15 {
		a := Angle{Value: FromInt(d), Unit: Degrees}
		b := Angle{Value: FromInt(d + 360), Unit: Degrees}
		for _, f := range []func(Angle) (Number, error){Sin, Cos, Tan} {
			x, errX := f(a)
			y, errY := f(b)
			if (errX == nil) != (errY == nil) || (errX == nil && !x.Equal(y)) {
				t.Fatalf("angle %d: %v/%v vs %v/%v", d, x, errX, y, errY)
			}
		}
	}
}

// Degree and radian paths agree with each other and with the standard library.
func TestDegreeAndRadianAgree(t *testing.T) {
	for d := -400.0; d <= 400; d += 3.7 {
		dn := FromFrac(int64(d*10), 10)
		df := float64(int64(d*10)) / 10
		rn := fromFloatMust(t, df*math.Pi/180)
		for name, f := range map[string]func(Angle) (Number, error){"sin": Sin, "cos": Cos} {
			a, err1 := f(Angle{Value: dn, Unit: Degrees})
			b, err2 := f(Angle{Value: rn, Unit: Radians})
			if err1 != nil || err2 != nil {
				t.Fatalf("%s(%v): %v %v", name, d, err1, err2)
			}
			if math.Abs(a.float()-b.float()) > 1e-13 {
				t.Errorf("%s(%v deg): degree path %v, radian path %v", name, d, a.float(), b.float())
			}
		}
		s, _ := Sin(Angle{Value: dn, Unit: Degrees})
		c, _ := Cos(Angle{Value: dn, Unit: Degrees})
		if math.Abs(s.float()*s.float()+c.float()*c.float()-1) > 1e-15 {
			t.Errorf("sin^2+cos^2 != 1 at %v", d)
		}
	}
}

func fromFloatMust(t *testing.T, f float64) Number {
	t.Helper()
	n, err := fromFloat(f, false)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTanUndefinedExactlyAtOddQuarterTurns(t *testing.T) {
	for k := int64(-5); k <= 5; k++ {
		if _, err := Tan(Angle{Value: FromInt(90 + 180*k), Unit: Degrees}); code(err) != "DOMAIN_ERROR" {
			t.Errorf("tan(%d deg): %v", 90+180*k, err)
		}
		if _, err := Tan(Angle{Value: FromFrac(1+2*k, 2), Unit: PiRadians}); code(err) != "DOMAIN_ERROR" {
			t.Errorf("tan((%d/2) pi): %v", 1+2*k, err)
		}
		// One part in 1e30 away is defined (no tolerance).
		off := Angle{Value: must(t, "90.000000000000000000000000000001"), Unit: Degrees}
		if _, err := Tan(off); err != nil {
			t.Errorf("tan near 90: %v", err)
		}
	}
}

func TestInverseTrig(t *testing.T) {
	exactDeg := []struct {
		f    func(Number, AngleUnit) (Angle, error)
		in   string
		want string
	}{
		{Asin, "0", "0"}, {Asin, "0.5", "30"}, {Asin, "1", "90"}, {Asin, "-0.5", "-30"}, {Asin, "-1", "-90"},
		{Acos, "1", "0"}, {Acos, "0.5", "60"}, {Acos, "0", "90"}, {Acos, "-0.5", "120"}, {Acos, "-1", "180"},
		{Atan, "0", "0"}, {Atan, "1", "45"}, {Atan, "-1", "-45"},
	}
	for _, tc := range exactDeg {
		got, err := tc.f(must(t, tc.in), Degrees)
		if err != nil || got.Unit != Degrees || got.Value.Token() != tc.want {
			t.Errorf("inverse(%s) degrees = %v, %v; want %s", tc.in, got, err, tc.want)
		}
	}
	exactRad := []struct {
		f    func(Number, AngleUnit) (Angle, error)
		in   string
		want string
	}{
		{Asin, "0.5", "1/6"}, {Asin, "1", "1/2"}, {Asin, "-1", "-1/2"},
		{Acos, "0.5", "1/3"}, {Acos, "0", "1/2"}, {Acos, "-1", "1"}, {Acos, "-0.5", "2/3"},
		{Atan, "1", "1/4"}, {Atan, "-1", "-1/4"},
	}
	for _, tc := range exactRad {
		got, err := tc.f(must(t, tc.in), Radians)
		if err != nil || got.Unit != PiRadians || got.Value.Token() != tc.want {
			t.Errorf("inverse(%s) radians = %v, %v; want pi*%s", tc.in, got, err, tc.want)
		}
	}
	if got, _ := Asin(Zero(), Radians); got.Unit != Radians || got.Value.Sign() != 0 {
		t.Errorf("asin(0) radians = %v", got)
	}
	approx := []struct {
		f    func(Number, AngleUnit) (Angle, error)
		in   string
		to   AngleUnit
		want string
	}{
		{Asin, "0.3", Degrees, "17.4576031237221"},
		{Asin, "0.3", Radians, "0.304692654015398"},
		{Acos, "0.3", Degrees, "72.5423968762779"},
		{Atan, "2", Degrees, "63.434948822922"},
		{Atan, "2", Radians, "1.10714871779409"},
		{Atan, "1e300", Radians, "1.5707963267949"},
	}
	for _, tc := range approx {
		got, err := tc.f(must(t, tc.in), tc.to)
		if err != nil || got.Value.Display() != tc.want {
			t.Errorf("inverse(%s, %d) = %v, %v; want %s", tc.in, tc.to, got.Value.Display(), err, tc.want)
		}
	}
	for _, in := range []string{"1.0000000001", "-2", "1e300"} {
		if _, err := Asin(must(t, in), Degrees); code(err) != "DOMAIN_ERROR" {
			t.Errorf("asin(%s): %v", in, err)
		}
		if _, err := Acos(must(t, in), Radians); code(err) != "DOMAIN_ERROR" {
			t.Errorf("acos(%s): %v", in, err)
		}
	}
}

func TestHyperbolic(t *testing.T) {
	cases := []struct {
		f    func(Number) (Number, error)
		in   string
		want string
	}{
		{Sinh, "0", "0"}, {Cosh, "0", "1"}, {Tanh, "0", "0"},
		{Sinh, "1", "1.1752011936438"}, {Cosh, "1", "1.54308063481524"}, {Tanh, "1", "0.761594155955765"},
		{Sinh, "-1", "-1.1752011936438"}, {Tanh, "100", "1"},
	}
	for _, tc := range cases {
		got, err := tc.f(must(t, tc.in))
		if err != nil || got.Display() != tc.want {
			t.Errorf("hyperbolic(%s) = %v, %v; want %s", tc.in, got, err, tc.want)
		}
	}
	if _, err := Sinh(FromInt(1000)); code(err) != "OUT_OF_RANGE" {
		t.Errorf("sinh(1000): %v", err)
	}
	if _, err := Cosh(FromInt(-1000)); code(err) != "OUT_OF_RANGE" {
		t.Errorf("cosh(-1000): %v", err)
	}
}
