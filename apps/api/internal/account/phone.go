package account

import "strings"

// Phone is a Pakistani mobile number in E.164 form: +923XXXXXXXXX.
//
// The type exists so that an un-normalised string cannot reach the database. The
// unique constraint on users.phone only enforces one account per number if every
// writer agrees on what the number looks like, and "03001234567" and
// "+923001234567" are the same SIM.
type Phone string

func (p Phone) String() string { return string(p) }

// Masked renders the number for display without showing the middle digits, so a
// shoulder-surfer on a shared phone learns nothing from the OTP screen.
//
//	+923001234567 -> +92 300 ••• ••67
func (p Phone) Masked() string {
	if len(p) != 13 {
		return string(p)
	}
	return "+92 " + string(p[3:6]) + " ••• ••" + string(p[11:])
}

// NormalisePhone converts any format a Pakistani user might type into E.164.
//
// Accepted: 03001234567, +923001234567, 00923001234567, 923001234567,
// 3001234567 — each with any mix of spaces, dashes, dots and brackets.
//
// Normalisation happens before anything else touches the input, including the
// rate limiter: limiting "0300 123 4567" separately from "+923001234567" is a
// bypass, not a formatting quirk.
func NormalisePhone(raw string) (Phone, error) {
	digits, plus := digitsOnly(raw)
	if digits == "" {
		return "", invalid(Problem{Field: "phone", Code: "phone_required", Message: "Enter your mobile number."})
	}

	national, ok := toNationalSignificant(digits, plus)
	if !ok {
		return "", unrecognisedPhone()
	}

	// A Pakistani mobile is exactly 3 followed by nine digits. Landlines and
	// short codes cannot receive an SMS reliably and cannot hold an account.
	if len(national) != 10 || national[0] != '3' {
		return "", unrecognisedPhone()
	}
	return Phone("+92" + national), nil
}

// toNationalSignificant strips whichever country-code notation was used and
// returns the part after "92".
func toNationalSignificant(digits string, plus bool) (string, bool) {
	switch {
	// "+92300…" — the leading plus makes the intent unambiguous.
	case plus:
		if !strings.HasPrefix(digits, "92") {
			return "", false
		}
		return digits[2:], true

	// "0092300…" — the IDD prefix, common when a number was copied from a
	// contact card saved abroad.
	case strings.HasPrefix(digits, "0092"):
		return digits[4:], true

	// "0300…" — the trunk prefix, how the number is written everywhere locally.
	case strings.HasPrefix(digits, "0"):
		return digits[1:], true

	// "92300…" — no prefix at all. Only read as a country code at full length,
	// so that a hypothetical national number starting 92 is not mangled.
	case strings.HasPrefix(digits, "92") && len(digits) == 12:
		return digits[2:], true

	// "300…" — the significant digits alone.
	default:
		return digits, true
	}
}

func unrecognisedPhone() error {
	return invalid(Problem{
		Field:   "phone",
		Code:    "phone_unrecognised",
		Message: "That does not look like a Pakistani mobile number. Try 0300 1234567.",
	})
}

// digitsOnly keeps the digits and remembers whether a leading plus was present.
// A plus anywhere other than the front is punctuation someone pasted, not a
// country-code marker.
func digitsOnly(raw string) (digits string, plus bool) {
	trimmed := strings.TrimSpace(raw)
	plus = strings.HasPrefix(trimmed, "+")

	var b strings.Builder
	b.Grow(len(trimmed))
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String(), plus
}
