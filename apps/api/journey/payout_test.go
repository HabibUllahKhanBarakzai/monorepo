package journey

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

// A seller can hold money and still have nowhere to be paid. The two facts are
// independent, and the payout request is what forces them to meet.
func TestAPayoutIsRefusedUntilTheSellerSaysWhereToSendIt(t *testing.T) {
	world := testdata.NewWorld(t)
	seller, available := sellerWithAvailableEarnings(t, world, "03001110001", "payoutseller", "03002220001")

	world.UseSessionToken(seller)
	readiness := world.Do(http.MethodGet, "/v1/me/payout-readiness", nil)
	if readiness.Status != http.StatusOK {
		t.Fatalf("readiness = %d %v", readiness.Status, readiness.Body)
	}
	if readiness.Body["phone_verified"] != true {
		t.Fatalf("phone axis = %v", readiness.Body)
	}
	if readiness.Body["can_request_payout"] != false {
		t.Fatalf("payout was reported as available with no destination: %v", readiness.Body)
	}
	if !hasBlocker(readiness, "payout_destination_missing") {
		t.Fatalf("blockers = %v", readiness.Body["blockers"])
	}
	if readiness.Body["payout_destination"] != nil {
		t.Fatalf("destination present before it was set: %v", readiness.Body)
	}

	refused := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	if refused.Status != http.StatusConflict {
		t.Fatalf("payout without a destination = %d %v", refused.Status, refused.Body)
	}
	if refused.Body["type"] != "https://preloved.pk/problems/payout-destination-missing" {
		t.Fatalf("problem type = %v", refused.Body)
	}

	set := world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())
	if set.Status != http.StatusOK {
		t.Fatalf("set destination = %d %v", set.Status, set.Body)
	}
	// The seller-facing read is masked. The full IBAN went in; it does not come
	// back out on an ordinary read.
	if set.Body["masked_identifier"] != "PK36 •••• 6702" {
		t.Fatalf("masked identifier = %v", set.Body)
	}
	if _, leaked := set.Body["account_identifier"]; leaked {
		t.Fatalf("the seller destination read echoed the full identifier: %v", set.Body)
	}

	ready := world.Do(http.MethodGet, "/v1/me/payout-readiness", nil)
	if ready.Body["can_request_payout"] != true || len(ready.Body["blockers"].([]any)) != 0 {
		t.Fatalf("readiness after setting a destination = %v", ready.Body)
	}

	tooMuch := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available + 1})
	if tooMuch.Status != http.StatusConflict || tooMuch.Body["type"] != "https://preloved.pk/problems/insufficient-earnings" {
		t.Fatalf("over-request = %d %v", tooMuch.Status, tooMuch.Body)
	}

	payout := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	if payout.Status != http.StatusCreated || payout.Body["status"] != "requested" {
		t.Fatalf("payout request = %d %v", payout.Status, payout.Body)
	}
	if payout.Body["destination_masked_identifier"] != "PK36 •••• 6702" || payout.Body["destination_kind"] != "bank" {
		t.Fatalf("seller payout destination = %v", payout.Body)
	}
	if _, leaked := payout.Body["destination_account_identifier"]; leaked {
		t.Fatalf("the seller payout representation carried the full identifier: %v", payout.Body)
	}
}

// The snapshot is the point of the whole design: operations is told where to
// send the money at request time, and the seller cannot change that afterwards.
func TestEditingAPayoutDestinationCannotRedirectARequestedTransfer(t *testing.T) {
	world := testdata.NewWorld(t)
	seller, available := sellerWithAvailableEarnings(t, world, "03001110002", "snapshotseller", "03002220002")

	world.UseSessionToken(seller)
	world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())
	payout := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	payoutID := payout.Body["id"].(string)

	replaced := world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.WalletDestination())
	if replaced.Status != http.StatusOK || replaced.Body["kind"] != "jazzcash" {
		t.Fatalf("replace destination = %d %v", replaced.Status, replaced.Body)
	}

	world.PromoteCurrentUserToAdmin()
	queue := world.Do(http.MethodGet, "/v1/maintenance/payments", nil)
	record := findPayout(t, queue, payoutID)
	if record["destination_kind"] != "bank" {
		t.Fatalf("the operations record followed the edit: %v", record)
	}
	// Operations cannot make a manual transfer from a mask, so this is the one
	// representation that carries the full identifier.
	if record["destination_account_identifier"] != "PK36SCBL0000001123456702" {
		t.Fatalf("operations snapshot identifier = %v", record)
	}
	if record["destination_account_holder"] != "Sana Riaz" || record["destination_bank_name"] != "Standard Chartered" {
		t.Fatalf("operations snapshot = %v", record)
	}

	// And the seller's own next request follows the new destination, so the
	// snapshot froze the transfer, not the seller.
	world.UseSessionToken(seller)
	failed := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payoutID, map[string]any{
		"action": "mark_failed", "note": "Bank rejected the transfer; retrying to the wallet.",
	})
	if failed.Status != http.StatusOK || failed.Body["status"] != "failed" {
		t.Fatalf("mark failed = %d %v", failed.Status, failed.Body)
	}
	retried := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	if retried.Status != http.StatusCreated || retried.Body["destination_kind"] != "jazzcash" {
		t.Fatalf("retried payout = %d %v", retried.Status, retried.Body)
	}
}

// A failed payout must not swallow the seller's money. The balance formula
// counts only requested and paid payouts, so failing one releases the amount.
func TestAFailedPayoutReleasesTheAmountAndRequiresANote(t *testing.T) {
	world := testdata.NewWorld(t)
	seller, available := sellerWithAvailableEarnings(t, world, "03001110003", "failedpayout", "03002220003")

	world.UseSessionToken(seller)
	world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())
	payout := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	payoutID := payout.Body["id"].(string)

	reserved := world.Do(http.MethodGet, "/v1/me/seller/payments", nil)
	if reserved.Body["available_paisa"] != float64(0) || reserved.Body["requested_paisa"] != float64(available) {
		t.Fatalf("balance while requested = %v", reserved.Body)
	}

	world.PromoteCurrentUserToAdmin()
	missingNote := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payoutID, map[string]any{"action": "mark_failed"})
	if missingNote.Status != http.StatusUnprocessableEntity {
		t.Fatalf("mark failed without a note = %d %v", missingNote.Status, missingNote.Body)
	}
	missingReference := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payoutID, map[string]any{"action": "mark_paid"})
	if missingReference.Status != http.StatusUnprocessableEntity {
		t.Fatalf("mark paid without a reference = %d %v", missingReference.Status, missingReference.Body)
	}

	failed := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payoutID, map[string]any{
		"action": "mark_failed", "note": "The IBAN was rejected by the receiving bank.",
	})
	if failed.Status != http.StatusOK || failed.Body["status"] != "failed" {
		t.Fatalf("mark failed = %d %v", failed.Status, failed.Body)
	}
	// A decided payout stays decided: a repeated or stale decision is refused
	// rather than quietly rewriting an operator's record.
	repeat := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payoutID, map[string]any{
		"action": "mark_paid", "manual_reference": "RAAST-9", "note": "Retrying the same payout row.",
	})
	if repeat.Status != http.StatusConflict {
		t.Fatalf("repeated decision = %d %v", repeat.Status, repeat.Body)
	}

	world.UseSessionToken(seller)
	released := world.Do(http.MethodGet, "/v1/me/seller/payments", nil)
	if released.Body["available_paisa"] != float64(available) || released.Body["requested_paisa"] != float64(0) {
		t.Fatalf("balance after a failed payout = %v", released.Body)
	}
	again := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	if again.Status != http.StatusCreated {
		t.Fatalf("re-request after failure = %d %v", again.Status, again.Body)
	}
}

// Validation lives in Go, not only in the browser. A malformed IBAN reaching the
// operations queue is a failed transfer, so the boundary refuses it.
func TestAPayoutDestinationIsValidatedAtTheAPIBoundary(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001110004", "destinationvalidation")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	transposed := testdata.BankDestination()
	transposed["account_identifier"] = "PK36SCBL0000001123456720"
	refused := world.Do(http.MethodPut, "/v1/me/payout-destination", transposed)
	if refused.Status != http.StatusUnprocessableEntity {
		t.Fatalf("transposed IBAN = %d %v", refused.Status, refused.Body)
	}
	if fields := refused.ProblemFields(); len(fields) != 1 || fields[0] != "account_identifier" {
		t.Fatalf("problem fields = %v", fields)
	}

	incomplete := map[string]any{"kind": "bank", "account_holder_name": "", "account_identifier": "nope", "bank_name": ""}
	partly := world.Do(http.MethodPut, "/v1/me/payout-destination", incomplete)
	if partly.Status != http.StatusUnprocessableEntity || len(partly.ProblemFields()) < 3 {
		t.Fatalf("expected every problem at once, got %d %v", partly.Status, partly.Body)
	}

	wallet := world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.WalletDestination())
	if wallet.Status != http.StatusOK || wallet.Body["masked_identifier"] != "+92 300 ••• ••67" {
		t.Fatalf("wallet destination = %d %v", wallet.Status, wallet.Body)
	}
	if _, present := wallet.Body["bank_name"]; present {
		t.Fatalf("a wallet destination reported a bank name: %v", wallet.Body)
	}

	// The owner has one route to their own full identifier, and it is the only
	// one anywhere in the API.
	own := world.Do(http.MethodGet, "/v1/me/payout-destination", nil)
	if own.Status != http.StatusOK || own.Body["account_identifier"] != "+923001234567" {
		t.Fatalf("owner destination read = %d %v", own.Status, own.Body)
	}
	if own.Body["masked_identifier"] != "+92 300 ••• ••67" {
		t.Fatalf("owner destination mask = %v", own.Body)
	}
}

// Payout readiness is a seller capability. A buyer has no earnings, no
// destination, and no route to either.
func TestABuyerCannotReachPayoutReadinessOrSetADestination(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001110005", "buyeronly")

	readiness := world.Do(http.MethodGet, "/v1/me/payout-readiness", nil)
	if readiness.Status != http.StatusForbidden {
		t.Fatalf("buyer readiness = %d %v", readiness.Status, readiness.Body)
	}
	set := world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())
	if set.Status != http.StatusForbidden {
		t.Fatalf("buyer destination write = %d %v", set.Status, set.Body)
	}
	anonymous := world.DoAnonymously(http.MethodGet, "/v1/me/payout-readiness", nil)
	if anonymous.Status != http.StatusUnauthorized {
		t.Fatalf("anonymous readiness = %d %v", anonymous.Status, anonymous.Body)
	}
}

// One seller's destination is invisible to another. There is no route that takes
// a seller identifier, which is the strongest form of that guarantee.
func TestOneSellerCannotReadAnotherSellersPayoutDestination(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001110006", "ownerseller")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())

	world.SignsUp("03001110007", "otherseller")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	// The route takes no seller identifier, so the strongest form of this
	// guarantee is that there is nothing to ask for. The second seller has no
	// destination, and says so, rather than inheriting the first one's.
	other := world.Do(http.MethodGet, "/v1/me/payout-destination", nil)
	if other.Status != http.StatusNotFound {
		t.Fatalf("destination read for a seller without one = %d %v", other.Status, other.Body)
	}
	readiness := world.Do(http.MethodGet, "/v1/me/payout-readiness", nil)
	if readiness.Body["payout_destination"] != nil {
		t.Fatalf("readiness leaked another seller's destination: %v", readiness.Body)
	}
	// And the account projection agrees with the payout surface.
	self := world.Do(http.MethodGet, "/v1/me", nil)
	verification := self.Body["verification"].(map[string]any)
	if verification["payout_destination_set"] != false {
		t.Fatalf("account axis = %v", verification)
	}
}

// The account read model is a projection of the same fact, not a second source
// of truth for it.
func TestSettingADestinationUpdatesTheAccountVerificationAxis(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001110008", "axisseller")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	before := world.Do(http.MethodGet, "/v1/me", nil)
	if before.Body["verification"].(map[string]any)["payout_destination_set"] != false {
		t.Fatalf("axis before = %v", before.Body["verification"])
	}
	world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.WalletDestination())
	after := world.Do(http.MethodGet, "/v1/me", nil)
	if after.Body["verification"].(map[string]any)["payout_destination_set"] != true {
		t.Fatalf("axis after = %v", after.Body["verification"])
	}
	// Phone verification is the axis that gates the account existing at all, and
	// it is the only identity check payouts depend on.
	if after.Body["verification"].(map[string]any)["phone_verified"] != true {
		t.Fatalf("phone axis = %v", after.Body["verification"])
	}
}

// A paid payout keeps the operator's reference and tells the seller about it.
func TestAPaidPayoutRecordsItsManualReferenceAndNotifiesTheSeller(t *testing.T) {
	world := testdata.NewWorld(t)
	seller, available := sellerWithAvailableEarnings(t, world, "03001110009", "paidpayout", "03002220009")

	world.UseSessionToken(seller)
	world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())
	payout := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": available})
	payoutID := payout.Body["id"].(string)

	world.PromoteCurrentUserToAdmin()
	paid := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payoutID, map[string]any{
		"action": "mark_paid", "manual_reference": "RAAST-PAYOUT-7781", "note": "Sent by IBFT.",
	})
	if paid.Status != http.StatusOK || paid.Body["status"] != "paid" || paid.Body["manual_reference"] != "RAAST-PAYOUT-7781" {
		t.Fatalf("mark paid = %d %v", paid.Status, paid.Body)
	}

	world.UseSessionToken(seller)
	summary := world.Do(http.MethodGet, "/v1/me/seller/payments", nil)
	if summary.Body["paid_paisa"] != float64(available) || summary.Body["available_paisa"] != float64(0) {
		t.Fatalf("balance after payment = %v", summary.Body)
	}
	history := summary.Body["payouts"].([]any)[0].(map[string]any)
	if history["manual_reference"] != "RAAST-PAYOUT-7781" || history["destination_masked_identifier"] != "PK36 •••• 6702" {
		t.Fatalf("seller payout history = %v", history)
	}
	notifications := world.Do(http.MethodGet, "/v1/me/notifications", nil)
	if !mentionsPayout(notifications, payoutID) {
		t.Fatalf("seller was not notified about the payout: %v", notifications.Body)
	}
}

// --- helpers -----------------------------------------------------------------------

// sellerWithAvailableEarnings drives the real flow that releases escrow: a
// published listing, a prepaid order, delivery, and the protected inspection
// window closing. Nothing here is arranged with SQL that the API can arrange.
func sellerWithAvailableEarnings(t *testing.T, world *testdata.World, sellerPhone, sellerHandle, buyerPhone string) (sellerSession string, availablePaisa int64) {
	t.Helper()

	world.SignsUp(sellerPhone, sellerHandle)
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession = world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	listing := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), uploadFiveImages(t, world)))
	if listing.Status != http.StatusCreated {
		t.Fatalf("listing = %d %v", listing.Status, listing.Body)
	}
	listingID := listing.Body["id"].(string)
	world.SetListingStatus(listingID, "published")

	world.SignsUp(buyerPhone, sellerHandle+"buyer")
	created := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(listingID, uuid.NewString()))
	if created.Status != http.StatusCreated {
		t.Fatalf("checkout = %d %v", created.Status, created.Body)
	}
	providerURL, err := url.Parse(created.Body["provider_redirect_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	paid := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": providerURL.Query().Get("attempt_id"), "token": providerURL.Query().Get("token"),
	})
	orderID := paid.Body["id"].(string)

	world.UseSessionToken(sellerSession)
	world.Do(http.MethodPost, "/v1/me/seller/orders/"+orderID, map[string]any{"action": "plan_fulfilment", "method": "dropoff"})
	world.PromoteCurrentUserToAdmin()
	world.Do(http.MethodPost, "/v1/maintenance/orders/"+orderID, map[string]any{"action": "mark_in_transit"})
	world.Do(http.MethodPost, "/v1/maintenance/orders/"+orderID, map[string]any{"action": "mark_delivered"})

	world.Clock.Advance(49 * time.Hour)
	if err := world.Orders.CompleteInspectionWindows(t.Context(), 100); err != nil {
		t.Fatal(err)
	}

	summary := world.Do(http.MethodGet, "/v1/me/seller/payments", nil)
	if summary.Status != http.StatusOK {
		t.Fatalf("seller payments = %d %v", summary.Status, summary.Body)
	}
	available, ok := summary.Body["available_paisa"].(float64)
	if !ok || available <= 0 {
		t.Fatalf("expected released earnings, got %v", summary.Body)
	}
	return sellerSession, int64(available)
}

func hasBlocker(response testdata.Response, blocker string) bool {
	raw, ok := response.Body["blockers"].([]any)
	if !ok {
		return false
	}
	for _, item := range raw {
		if item == blocker {
			return true
		}
	}
	return false
}

func findPayout(t *testing.T, response testdata.Response, payoutID string) map[string]any {
	t.Helper()
	for _, item := range response.Body["payouts"].([]any) {
		record := item.(map[string]any)
		if record["id"] == payoutID {
			return record
		}
	}
	t.Fatalf("payout %s is missing from the operations queue: %v", payoutID, response.Body)
	return nil
}

func mentionsPayout(response testdata.Response, payoutID string) bool {
	raw, ok := response.Body["notifications"].([]any)
	if !ok {
		return false
	}
	for _, item := range raw {
		notice := item.(map[string]any)
		if notice["resource_kind"] == "payout" && notice["resource_id"] == payoutID {
			return true
		}
	}
	return false
}
