package currency

import (
	"strings"
	"testing"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

func TestParseAmountAccepts(t *testing.T) {
	cases := []struct{ in, text, display string }{
		{"250", "250", "250"},
		{"  250  ", "250", "250"},            // surrounding spaces ignored
		{"\t12.5\t", "12.5", "12.5"},         // and tabs
		{"250.", "250.", "250"},              // a trailing point is accepted while typing
		{".5", ".5", "0.5"},                  // a leading point is accepted
		{"0", "0", "0"},                      //
		{"0.000001", "0.000001", "0.000001"}, // 6 decimals
		{"007", "007", "7"},                  // leading zeros are digits
		{"999999999999999", "999999999999999", "999999999999999"},
		{"999999999999999.999999", "999999999999999.999999", "1000000000000000"}, // Display rounds to 15 digits, the value is exact
		{"123456789012345.1", "123456789012345.1", "123456789012345"},
	}
	for _, c := range cases {
		got, err := ParseAmount(c.in)
		if err != nil {
			t.Errorf("ParseAmount(%q) failed: %v", c.in, err)
			continue
		}
		if got.Text != c.text {
			t.Errorf("ParseAmount(%q).Text = %q, want %q", c.in, got.Text, c.text)
		}
		if d := got.Value.Display(); d != c.display {
			t.Errorf("ParseAmount(%q).Value = %q, want %q", c.in, d, c.display)
		}
	}
}

func TestParseAmountRejects(t *testing.T) {
	cases := []struct{ in, message string }{
		{"", msgAmountEmpty},
		{"   ", msgAmountEmpty},
		{"-5", msgAmountNegative},
		{"-", msgAmountNegative},
		{"-0", msgAmountNegative},
		{"+5", msgAmountFormat},
		{"1e3", msgAmountFormat},
		{"1E3", msgAmountFormat},
		{"1,000", msgAmountFormat},
		{"1 000", msgAmountFormat},
		{"12 34", msgAmountFormat},
		{".", msgAmountFormat},
		{"..5", msgAmountFormat},
		{"1.2.3", msgAmountFormat},
		{"abc", msgAmountFormat},
		{"1/2", msgAmountFormat},
		{"NaN", msgAmountFormat},
		{"Infinity", msgAmountFormat},
		{"0x10", msgAmountFormat},
		{"٣", msgAmountFormat},                  // an Arabic-Indic digit is not an ASCII digit
		{" 250", msgAmountFormat},               // a no-break space is not a space to trim
		{"1234567890123456", msgAmountDigits},   // 16 integer digits
		{"1234567890123456.5", msgAmountDigits}, // digits are checked before decimals
		{"0.1234567", msgAmountDecimals},        // 7 decimals
		{".1234567", msgAmountDecimals},         //
		{"1234567890123456.1234567", msgAmountDigits},
	}
	for _, c := range cases {
		_, err := ParseAmount(c.in)
		e, ok := apperr.As(err)
		if !ok {
			t.Errorf("ParseAmount(%q) = %v, want an apperr error", c.in, err)
			continue
		}
		if e.Code != CodeInvalidAmount || e.Kind != apperr.KindInvalidInput {
			t.Errorf("ParseAmount(%q) = %s kind %d", c.in, e.Code, e.Kind)
		}
		if e.Message != c.message {
			t.Errorf("ParseAmount(%q) message = %q, want %q", c.in, e.Message, c.message)
		}
	}
}

func TestParseAmountLongInputIsBounded(t *testing.T) {
	_, err := ParseAmount(strings.Repeat("9", 100000))
	if e, ok := apperr.As(err); !ok || e.Message != msgAmountDigits {
		t.Errorf("long input = %v", err)
	}
}

func FuzzParseAmount(f *testing.F) {
	for _, seed := range []string{"250", ".5", "250.", "-1", "1e3", "", "1 2", "0.0000001", "\x00", "٣"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		got, err := ParseAmount(in)
		if err != nil {
			if e, ok := apperr.As(err); !ok || e.Code != CodeInvalidAmount {
				t.Fatalf("ParseAmount(%q) failed with %v", in, err)
			}
			return
		}
		if !amountPattern.MatchString(got.Text) || got.Value.Sign() < 0 {
			t.Fatalf("ParseAmount(%q) accepted %q (sign %d)", in, got.Text, got.Value.Sign())
		}
		if again, err := ParseAmount(got.Text); err != nil || again.Text != got.Text {
			t.Fatalf("accepted text %q is not stable", got.Text)
		}
	})
}
