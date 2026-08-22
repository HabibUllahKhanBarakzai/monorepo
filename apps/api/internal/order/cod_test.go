package order

import (
	"testing"

	"github.com/prelovedpk/preloved/apps/api/internal/money"
)

func TestPlanCODOption(t *testing.T) {
	t.Parallel()
	const item = money.Paisa(2_000_000)
	const delivery = money.Paisa(25_000)
	const protection = money.Paisa(105_000)
	tests := []struct {
		name           string
		completed      int64
		listingEnabled bool
		sellerEnabled  bool
		sellerCeiling  money.Paisa
		eligible       bool
		reason         string
		buyerCeiling   money.Paisa
	}{
		{name: "requires prepaid history", listingEnabled: true, sellerEnabled: true, sellerCeiling: 10_000_000, reason: "prepaid_history_required"},
		{name: "seller disabled", completed: 1, listingEnabled: true, sellerCeiling: 10_000_000, reason: "seller_disabled", buyerCeiling: 2_500_000},
		{name: "listing disabled", completed: 1, sellerEnabled: true, sellerCeiling: 10_000_000, reason: "listing_disabled", buyerCeiling: 2_500_000},
		{name: "seller ceiling", completed: 3, listingEnabled: true, sellerEnabled: true, sellerCeiling: 1_000_000, reason: "seller_ceiling_exceeded", buyerCeiling: 10_000_000},
		{name: "buyer ceiling", completed: 1, listingEnabled: true, sellerEnabled: true, sellerCeiling: 10_000_000, reason: "buyer_ceiling_exceeded", buyerCeiling: 2_500_000},
		{name: "eligible", completed: 1, listingEnabled: true, sellerEnabled: true, sellerCeiling: 10_000_000, eligible: true, reason: "eligible", buyerCeiling: 2_500_000},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidateItem := item
			if test.name == "buyer ceiling" {
				candidateItem = 3_000_000
			}
			got := planCODOption(candidateItem, delivery, protection, test.completed, test.listingEnabled, test.sellerEnabled, test.sellerCeiling)
			if got.Eligible != test.eligible || got.Reason != test.reason || got.BuyerTrustCeiling != test.buyerCeiling {
				t.Fatalf("planCODOption() = eligible %v, reason %q, buyer ceiling %d", got.Eligible, got.Reason, got.BuyerTrustCeiling)
			}
			if got.Advance != delivery || got.AmountDue != candidateItem+protection {
				t.Fatalf("charges = advance %d, due %d", got.Advance, got.AmountDue)
			}
		})
	}
}

func TestCODTrustCeiling(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		completed int64
		want      money.Paisa
	}{
		{0, 0}, {1, 2_500_000}, {2, 2_500_000}, {3, 10_000_000}, {9, 10_000_000}, {10, 25_000_000},
	} {
		if got := codTrustCeiling(test.completed); got != test.want {
			t.Fatalf("codTrustCeiling(%d) = %d, want %d", test.completed, got, test.want)
		}
	}
}
