package calc

import "testing"

// num builds an exact value from a decimal or fraction token for a test table.
func num(t *testing.T, s string) Number {
	t.Helper()
	n, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return n
}

// The expected strings were computed independently with 90-digit decimal
// arithmetic (Python decimal, ROUND_HALF_UP on the magnitude), not with this
// package.
func TestFixedString(t *testing.T) {
	cases := []struct {
		in     string
		places int
		want   string
	}{
		{"1/8", 2, "0.13"},        // exactly half rounds away from zero
		{"0.124999", 2, "0.12"},   // just below half
		{"2.5", 0, "3"},           // no point at zero places
		{"-2.5", 0, "-3"},         // away from zero for negatives
		{"-1/250", 2, "0.00"},     // never a negative zero
		{"-1/200", 2, "-0.01"},    // exactly half, negative
		{"0", 2, "0.00"},          // zero keeps its places
		{"0", 0, "0"},             //
		{"1/3", 5, "0.33333"},     //
		{"2/3", 5, "0.66667"},     //
		{"1e-7", 6, "0.000000"},   // below the last place
		{"5e-7", 6, "0.000001"},   // exactly half at the last place
		{"999.995", 2, "1000.00"}, // carry into a new digit
		{"0.999", 0, "1"},         //
		{"100000000000000000000", 2, "100000000000000000000.00"},
		{"999999999999999.999999", 6, "999999999999999.999999"},
		{"12345678/1000000", 2, "12.35"},
		{"12.5", 0, "13"},
		{"250", 0, "250"},
		{"1.005", 2, "1.01"}, // exact decimal: no binary-float surprise
	}
	for _, c := range cases {
		if got := num(t, c.in).FixedString(c.places); got != c.want {
			t.Errorf("FixedString(%s, %d) = %q, want %q", c.in, c.places, got, c.want)
		}
	}
}

func TestFixedStringOfComputedValues(t *testing.T) {
	// 250 USD in EUR at the cross rate 1 / 1.0704, from exact arithmetic.
	rate, err := Div(One(), num(t, "1.0704"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := Mul(num(t, "250"), rate)
	if err != nil {
		t.Fatal(err)
	}
	if got := result.FixedString(2); got != "233.56" {
		t.Errorf("2 places = %q", got)
	}
	if got := result.FixedString(6); got != "233.557549" {
		t.Errorf("6 places = %q", got)
	}
}

func TestFixedStringClampsPlaces(t *testing.T) {
	third := num(t, "1/3")
	if got := third.FixedString(-4); got != "0" {
		t.Errorf("negative places = %q, want 0 places", got)
	}
	if got := third.FixedString(MaxFixedPlaces + 50); len(got) != 2+MaxFixedPlaces {
		t.Errorf("huge places = %q (%d chars), want %d", got, len(got), 2+MaxFixedPlaces)
	}
}

// ratio is a/b computed exactly, for operands that are decimals.
func ratio(t *testing.T, a, b string) Number {
	t.Helper()
	n, err := Div(num(t, a), num(t, b))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSignificantString(t *testing.T) {
	cases := []struct {
		in     string
		digits int
		want   string
	}{
		{"625/669", 6, "0.93423"},         // 1 / 1.0704, trailing zero trimmed
		{"1", 6, "1"},                     //
		{"0", 6, "0"},                     //
		{"507425e-10", 6, "0.0000507425"}, // would be 5.07425e-5 in Display
		{"12345678", 6, "12345700"},       // padded with zeros, not exponent form
		{"123456789e-12", 6, "0.000123457"},
		{"9999995/10", 6, "1000000"},     // carry into a new digit
		{"-1/2", 6, "-0.5"},              //
		{"0.96", 0, "1"},                 // fewer than one digit is one digit
		{"1/3", 15, "0.333333333333333"}, //
	}
	for _, c := range cases {
		if got := num(t, c.in).SignificantString(c.digits); got != c.want {
			t.Errorf("SignificantString(%s, %d) = %q, want %q", c.in, c.digits, got, c.want)
		}
	}

	// Cross rates between decimal quotes, from exact division.
	for _, c := range []struct{ a, b, want string }{
		{"1", "173.42", "0.00576635"}, // a small rate stays a plain decimal
		{"173.42", "1.0704", "162.014"},
		{"0.83885", "173.42", "0.0048371"},
		{"100", "173.42", "0.576635"},
	} {
		if got := ratio(t, c.a, c.b).SignificantString(6); got != c.want {
			t.Errorf("SignificantString(%s / %s, 6) = %q, want %q", c.a, c.b, got, c.want)
		}
	}
}

// The rounding helpers are additive: they must not change how any value is
// displayed or tokenised for the other modes.
func TestRoundingHelpersLeaveDisplayAndTokenUnchanged(t *testing.T) {
	cases := []struct{ in, display, token string }{
		{"1/3", "0.333333333333333", "1/3"},
		{"0.1", "0.1", "1/10"},
		{"1e-8", "1e-8", "1/100000000"},
		{"1500000000000000000000", "1.5e+21", "1500000000000000000000"},
		{"-2.5", "-2.5", "-5/2"},
	}
	for _, c := range cases {
		n := num(t, c.in)
		_ = n.FixedString(2)
		_ = n.SignificantString(6)
		if got := n.Display(); got != c.display {
			t.Errorf("Display(%s) = %q, want %q", c.in, got, c.display)
		}
		if got := n.Token(); got != c.token {
			t.Errorf("Token(%s) = %q, want %q", c.in, got, c.token)
		}
	}
}
