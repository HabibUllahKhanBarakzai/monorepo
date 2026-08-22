package payoutdestination

import (
	"errors"
	"testing"

	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

func TestABankDestinationIsNormalisedAndMasked(t *testing.T) {
	destination, err := Normalise(Draft{
		Kind:              "bank",
		AccountHolderName: "  Sana   Riaz ",
		AccountIdentifier: "pk36 scbl 0000 0011 2345 6702",
		BankName:          " Standard  Chartered ",
	})
	if err != nil {
		t.Fatalf("normalise a valid bank destination: %v", err)
	}
	if destination.AccountIdentifier != "PK36SCBL0000001123456702" {
		t.Fatalf("normalised IBAN = %q", destination.AccountIdentifier)
	}
	if destination.AccountHolderName != "Sana Riaz" || destination.BankName != "Standard Chartered" {
		t.Fatalf("collapsed names = %q / %q", destination.AccountHolderName, destination.BankName)
	}
	if destination.MaskedIdentifier != "PK36 •••• 6702" {
		t.Fatalf("masked IBAN = %q", destination.MaskedIdentifier)
	}
	if destination.Masked().MaskedIdentifier != destination.MaskedIdentifier {
		t.Fatal("the masked view must not re-derive the mask")
	}
}

// A transposed digit keeps the shape and breaks the checksum. That is the whole
// reason the mod-97 check exists: a length test would let this through, and the
// money would arrive at somebody else's account.
func TestATransposedIBANDigitIsRefused(t *testing.T) {
	_, err := Normalise(Draft{
		Kind: "bank", AccountHolderName: "Sana Riaz",
		AccountIdentifier: "PK36SCBL0000001123456720", BankName: "Standard Chartered",
	})
	assertProblem(t, err, "account_identifier", "iban")
}

func TestABankDestinationRequiresABankName(t *testing.T) {
	_, err := Normalise(Draft{
		Kind: "bank", AccountHolderName: "Sana Riaz",
		AccountIdentifier: "PK36SCBL0000001123456702",
	})
	assertProblem(t, err, "bank_name", "required")
}

func TestAWalletDestinationNormalisesTheMobileNumber(t *testing.T) {
	for _, kind := range []string{"jazzcash", "easypaisa"} {
		destination, err := Normalise(Draft{
			Kind: kind, AccountHolderName: "Sana Riaz", AccountIdentifier: "0300 123 4567",
		})
		if err != nil {
			t.Fatalf("%s destination: %v", kind, err)
		}
		if destination.AccountIdentifier != "+923001234567" {
			t.Fatalf("%s identifier = %q", kind, destination.AccountIdentifier)
		}
		if destination.MaskedIdentifier != "+92 300 ••• ••67" {
			t.Fatalf("%s mask = %q", kind, destination.MaskedIdentifier)
		}
		if destination.BankName != "" {
			t.Fatalf("%s carried a bank name", kind)
		}
	}
}

func TestAWalletDestinationRefusesALandline(t *testing.T) {
	_, err := Normalise(Draft{
		Kind: "jazzcash", AccountHolderName: "Sana Riaz", AccountIdentifier: "042 35880000",
	})
	assertProblem(t, err, "account_identifier", "wallet_number")
}

func TestAWalletDestinationRefusesABankName(t *testing.T) {
	_, err := Normalise(Draft{
		Kind: "easypaisa", AccountHolderName: "Sana Riaz",
		AccountIdentifier: "03001234567", BankName: "Standard Chartered",
	})
	assertProblem(t, err, "bank_name", "not_applicable")
}

func TestAnUnknownKindIsRefused(t *testing.T) {
	_, err := Normalise(Draft{Kind: "paypal", AccountHolderName: "Sana Riaz", AccountIdentifier: "sana@example.test"})
	assertProblem(t, err, "kind", "destination_kind")
}

// Every problem at once: a seller filling the form badly should not have to
// submit three times to learn three things.
func TestEveryProblemIsReportedTogether(t *testing.T) {
	_, err := Normalise(Draft{Kind: "bank", AccountHolderName: "", AccountIdentifier: "nope", BankName: ""})
	var invalid validation.Invalid
	if !errors.As(err, &invalid) {
		t.Fatalf("expected a validation failure, got %v", err)
	}
	fields := map[string]bool{}
	for _, problem := range invalid.Problems {
		fields[problem.Field] = true
	}
	for _, field := range []string{"account_holder_name", "bank_name", "account_identifier"} {
		if !fields[field] {
			t.Fatalf("missing a problem for %s: %v", field, invalid.Problems)
		}
	}
}

func assertProblem(t *testing.T, err error, field, code string) {
	t.Helper()
	var invalid validation.Invalid
	if !errors.As(err, &invalid) {
		t.Fatalf("expected a validation failure, got %v", err)
	}
	for _, problem := range invalid.Problems {
		if problem.Field == field && problem.Code == code {
			return
		}
	}
	t.Fatalf("expected a %s/%s problem, got %v", field, code, invalid.Problems)
}
