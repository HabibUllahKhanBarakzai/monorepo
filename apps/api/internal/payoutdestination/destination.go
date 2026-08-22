package payoutdestination

import (
	"strings"
	"unicode"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

// ibanLength is the fixed length of a Pakistani IBAN: PK, two check digits,
// a four-letter bank code, and sixteen alphanumeric characters.
const ibanLength = 24

// Normalise validates and canonicalises a payout destination in Go.
//
// The browser cannot be the only place this happens. A destination is where
// real money is sent by hand by an operator reading a queue, so a malformed
// IBAN is not a form annoyance — it is a failed transfer and a support case.
func Normalise(draft Draft) (Destination, error) {
	var problems []validation.Problem

	kind := Kind(strings.ToLower(strings.TrimSpace(draft.Kind)))
	if !kind.Known() {
		problems = append(problems, validation.Problem{
			Field: "kind", Code: "destination_kind",
			Message: "Choose a bank account, JazzCash, or Easypaisa.",
		})
	}

	holder := collapseSpaces(draft.AccountHolderName)
	switch {
	case holder == "":
		problems = append(problems, validation.Problem{
			Field: "account_holder_name", Code: "required",
			Message: "Enter the name on the account.",
		})
	case len([]rune(holder)) < 2 || len([]rune(holder)) > 120:
		problems = append(problems, validation.Problem{
			Field: "account_holder_name", Code: "length",
			Message: "Use between 2 and 120 characters for the account holder name.",
		})
	}

	destination := Destination{Kind: kind, AccountHolderName: holder}

	switch kind {
	case Bank:
		bank := collapseSpaces(draft.BankName)
		if len([]rune(bank)) < 2 || len([]rune(bank)) > 120 {
			problems = append(problems, validation.Problem{
				Field: "bank_name", Code: "required",
				Message: "Enter the bank that holds the account.",
			})
		}
		destination.BankName = bank

		iban := normaliseIBAN(draft.AccountIdentifier)
		if !validIBAN(iban) {
			problems = append(problems, validation.Problem{
				Field: "account_identifier", Code: "iban",
				Message: "Enter the 24-character IBAN from your bank app, like PK36SCBL0000001123456702.",
			})
			break
		}
		destination.AccountIdentifier = iban
		destination.MaskedIdentifier = maskIBAN(iban)

	case JazzCash, Easypaisa:
		if collapseSpaces(draft.BankName) != "" {
			problems = append(problems, validation.Problem{
				Field: "bank_name", Code: "not_applicable",
				Message: "A wallet destination does not take a bank name.",
			})
		}
		phone, err := account.NormalisePhone(draft.AccountIdentifier)
		if err != nil {
			problems = append(problems, validation.Problem{
				Field: "account_identifier", Code: "wallet_number",
				Message: "Enter the mobile number registered to the wallet, like 0300 1234567.",
			})
			break
		}
		destination.AccountIdentifier = phone.String()
		destination.MaskedIdentifier = phone.Masked()
	}

	if len(problems) > 0 {
		return Destination{}, validation.Invalid{Problems: problems}
	}
	return destination, nil
}

// normaliseIBAN uppercases and strips the spaces banks print for readability.
func normaliseIBAN(raw string) string {
	var out strings.Builder
	out.Grow(ibanLength)
	for _, symbol := range strings.ToUpper(raw) {
		if unicode.IsLetter(symbol) || unicode.IsDigit(symbol) {
			out.WriteRune(symbol)
		}
	}
	return out.String()
}

// validIBAN checks the Pakistani shape and then the ISO 13616 mod-97 checksum.
//
// The checksum is the point: it catches the transposed digit that a length check
// cannot, and a transposed digit in an IBAN is money sent to a stranger.
func validIBAN(value string) bool {
	if len(value) != ibanLength || !strings.HasPrefix(value, "PK") {
		return false
	}
	if !isDigits(value[2:4]) || !isUpperLetters(value[4:8]) {
		return false
	}
	// Move the country code and check digits to the end, then read the whole
	// string as one base-10 number with A=10 … Z=35.
	rearranged := value[4:] + value[:4]
	remainder := 0
	for _, symbol := range rearranged {
		switch {
		case symbol >= '0' && symbol <= '9':
			remainder = remainder*10 + int(symbol-'0')
		case symbol >= 'A' && symbol <= 'Z':
			remainder = remainder*100 + int(symbol-'A') + 10
		default:
			return false
		}
		remainder %= 97
	}
	return remainder == 1
}

// maskIBAN keeps the country and bank prefix a seller recognises and the last
// four digits they can check against their bank app, and nothing else.
//
//	PK36SCBL0000001123456702 -> PK36 •••• 6702
func maskIBAN(iban string) string {
	return iban[:4] + " •••• " + iban[len(iban)-4:]
}

func isDigits(value string) bool {
	for _, symbol := range value {
		if symbol < '0' || symbol > '9' {
			return false
		}
	}
	return len(value) > 0
}

func isUpperLetters(value string) bool {
	for _, symbol := range value {
		if symbol < 'A' || symbol > 'Z' {
			return false
		}
	}
	return len(value) > 0
}

func collapseSpaces(raw string) string { return strings.Join(strings.Fields(raw), " ") }
