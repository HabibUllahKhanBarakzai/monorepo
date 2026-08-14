package account

import (
	"errors"
	"testing"
)

// The formats below are the ones people actually type: the trunk-prefixed local
// form, the E.164 form a contact card produces, the IDD form from a number saved
// abroad, and every one of them with the spacing a person adds by hand.
func TestNormalisePhoneAcceptsEveryPakistaniFormat(t *testing.T) {
	const expected = Phone("+923001234567")

	for _, raw := range []string{
		"03001234567",
		"0300 1234567",
		"0300-123-4567",
		"(0300) 123 4567",
		"+923001234567",
		"+92 300 1234567",
		"+92-300-1234567",
		"00923001234567",
		"0092 300 1234567",
		"923001234567",
		"3001234567",
		"  03001234567  ",
	} {
		t.Run(raw, func(t *testing.T) {
			normalised, err := NormalisePhone(raw)
			if err != nil {
				t.Fatalf("NormalisePhone(%q) returned %v, want no error", raw, err)
			}
			if normalised != expected {
				t.Errorf("NormalisePhone(%q) = %q, want %q", raw, normalised, expected)
			}
		})
	}
}

func TestNormalisePhoneRejectsWhatCannotHoldAnAccount(t *testing.T) {
	cases := map[string]string{
		"empty":              "",
		"punctuation only":   "---",
		"letters":            "0300abcdefg",
		"landline":           "0421234567",   // Lahore landline: cannot receive an SMS
		"too short":          "0300123456",   // one digit missing
		"too long":           "030012345678", // one digit extra
		"indian mobile":      "+919812345678",
		"uk mobile":          "+447700900000",
		"wrong mobile digit": "+924001234567", // Pakistani mobiles are 3XX
	}

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := NormalisePhone(raw); err == nil {
				t.Fatalf("NormalisePhone(%q) succeeded, want a problem", raw)
			}
		})
	}
}

// The rate limiter keys on the normalised number, so two spellings of one SIM
// must not produce two buckets. This is the property that makes the limit a
// limit rather than a speed bump.
func TestNormalisePhoneCollapsesSpellingsOfOneSim(t *testing.T) {
	first, err := NormalisePhone("0321 999 8877")
	if err != nil {
		t.Fatal(err)
	}
	second, err := NormalisePhone("+92-321-9998877")
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Errorf("same SIM normalised to %q and %q", first, second)
	}
}

func TestNormalisePhoneReportsAProblemOnTheRightField(t *testing.T) {
	_, err := NormalisePhone("hello")

	var invalidErr Invalid
	if !errors.As(err, &invalidErr) {
		t.Fatalf("got %T, want Invalid", err)
	}
	if len(invalidErr.Problems) != 1 {
		t.Fatalf("got %d problems, want 1", len(invalidErr.Problems))
	}
	if field := invalidErr.Problems[0].Field; field != "phone" {
		t.Errorf("problem on field %q, want %q", field, "phone")
	}
}

func TestMaskedHidesTheMiddleDigits(t *testing.T) {
	masked := Phone("+923001234567").Masked()

	if want := "+92 300 ••• ••67"; masked != want {
		t.Errorf("Masked() = %q, want %q", masked, want)
	}
	// The point of the mask is that the OTP screen on a shared phone does not
	// disclose the number, so the significant middle must not survive.
	if contains(masked, "12345") {
		t.Errorf("Masked() = %q, which still shows the middle digits", masked)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
