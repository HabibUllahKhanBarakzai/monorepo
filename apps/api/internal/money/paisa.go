// Package money holds the one numeric type this codebase uses for amounts.
//
// Money is always an integer count of paisa. There is no float anywhere in this
// repository, and mixing an amount with a plain integer is a compile error.
package money

import "strconv"

// Paisa is an amount in the smallest unit of the Pakistani rupee. 100 paisa is
// one rupee.
type Paisa int64

// Rupees renders the amount for display, e.g. "1,250.00".
func (p Paisa) Rupees() string {
	sign := ""
	if p < 0 {
		sign, p = "-", -p
	}
	whole, fraction := int64(p)/100, int64(p)%100
	return sign + group(whole) + "." + pad2(fraction)
}

func (p Paisa) String() string { return "PKR " + p.Rupees() }

// BasisPoints is one hundredth of a percent. Commission, withholding and the
// buyer protection fee are all expressed this way so that a rate can never be
// mistaken for a percentage.
type BasisPoints int32

// Of applies the rate, truncating toward zero. Rounding policy for money that
// leaves the platform belongs with the payout slice, not here.
func (b BasisPoints) Of(amount Paisa) Paisa {
	return Paisa(int64(amount) * int64(b) / 10_000)
}

// group inserts thousands separators. Pakistani digit grouping (lakh/crore) is a
// presentation decision for the web app; the API renders plain groups of three.
func group(n int64) string {
	digits := strconv.FormatInt(n, 10)
	if len(digits) <= 3 {
		return digits
	}
	lead := len(digits) % 3
	if lead == 0 {
		lead = 3
	}
	out := digits[:lead]
	for i := lead; i < len(digits); i += 3 {
		out += "," + digits[i:i+3]
	}
	return out
}

func pad2(n int64) string {
	if n < 10 {
		return "0" + strconv.FormatInt(n, 10)
	}
	return strconv.FormatInt(n, 10)
}
