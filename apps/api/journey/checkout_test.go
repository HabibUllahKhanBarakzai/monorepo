package journey

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestBuyerChecksOutThroughHostedProviderWithoutSendingCardDetails(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001112222", "sellernoor1")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	listingDraft := validListingBody(category["id"].(string), uploadFiveImages(t, world))
	listingDraft["inventory_mode"] = "one_of_one"
	listingDraft["quantity"] = 1
	createdListing := world.Do(http.MethodPost, "/v1/me/listings", listingDraft)
	listingID := createdListing.Body["id"].(string)
	world.SetListingStatus(listingID, "published")

	world.SignsUp("03003334444", "buyerayla1")
	idempotencyKey := uuid.NewString()
	request := checkoutRequest(listingID, idempotencyKey)
	created := world.Do(http.MethodPost, "/v1/me/orders", request)
	if created.Status != http.StatusCreated {
		t.Fatalf("create order returned %d: %v", created.Status, created.Body)
	}
	if created.Body["status"] != "pending_payment" || created.Body["provider"] != "demo_hosted" {
		t.Fatalf("pending hosted order = %v", created.Body)
	}
	if created.Body["item_price_paisa"] != float64(1_250_000) ||
		created.Body["buyer_protection_paisa"] != float64(67_500) ||
		created.Body["delivery_fee_paisa"] != float64(25_000) ||
		created.Body["total_paisa"] != float64(1_342_500) {
		t.Fatalf("money lines = %v", created.Body)
	}
	if got := world.Count("select count(*) from orders where listing_id = $1", listingID); got != 1 {
		t.Fatalf("orders = %d, want 1", got)
	}

	// The same submit is idempotent even though the one-of-one listing is now reserved.
	repeated := world.Do(http.MethodPost, "/v1/me/orders", request)
	if repeated.Status != http.StatusCreated || repeated.Body["id"] != created.Body["id"] {
		t.Fatalf("repeated checkout = %d %v", repeated.Status, repeated.Body)
	}
	if got := world.Count("select count(*) from orders where listing_id = $1", listingID); got != 1 {
		t.Fatalf("orders after repeat = %d, want 1", got)
	}

	providerURL, err := url.Parse(created.Body["provider_redirect_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	confirmed := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": providerURL.Query().Get("attempt_id"),
		"token":      providerURL.Query().Get("token"),
	})
	if confirmed.Status != http.StatusOK || confirmed.Body["status"] != "paid" || confirmed.Body["paid_at"] == nil {
		t.Fatalf("provider confirmation returned %d: %v", confirmed.Status, confirmed.Body)
	}
	if got := world.Count("select count(*) from payment_attempts where order_id = $1 and status = 'paid'", created.Body["id"]); got != 1 {
		t.Fatalf("paid attempts = %d, want 1", got)
	}
	if got := world.Count("select count(*) from listings where id = $1 and status = 'sold'", listingID); got != 1 {
		t.Fatalf("sold listings = %d, want 1", got)
	}
}

func TestProviderConfirmationRejectsTheWrongTokenAndLeavesOrderUnpaid(t *testing.T) {
	world, listingID := checkoutWorld(t)
	created := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(listingID, uuid.NewString()))
	refused := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": created.Body["payment_attempt_id"],
		"token":      "not-the-provider-token",
	})
	if refused.Status != http.StatusForbidden {
		t.Fatalf("wrong provider token returned %d: %v", refused.Status, refused.Body)
	}
	order := world.Do(http.MethodGet, "/v1/me/orders/"+created.Body["id"].(string), nil)
	if order.Body["status"] != "pending_payment" {
		t.Fatalf("order status after rejected token = %v", order.Body)
	}
}

func TestBuyerCannotCheckoutTheirOwnListing(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03007778888", "owner")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	created := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), uploadFiveImages(t, world)))
	listingID := created.Body["id"].(string)
	world.SetListingStatus(listingID, "published")

	refused := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(listingID, uuid.NewString()))
	if refused.Status != http.StatusConflict || world.Count("select count(*) from orders") != 0 {
		t.Fatalf("own checkout returned %d: %v", refused.Status, refused.Body)
	}
}

func TestAbandonedHostedPaymentExpiresAndReleasesInventory(t *testing.T) {
	world, listingID := checkoutWorld(t)
	created := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(listingID, uuid.NewString()))
	if created.Status != http.StatusCreated {
		t.Fatalf("create order returned %d: %v", created.Status, created.Body)
	}
	world.Clock.Advance(16 * time.Minute)
	if err := world.Orders.ExpireStale(t.Context(), 100); err != nil {
		t.Fatal(err)
	}
	order := world.Do(http.MethodGet, "/v1/me/orders/"+created.Body["id"].(string), nil)
	if order.Body["status"] != "cancelled" {
		t.Fatalf("expired order = %v", order.Body)
	}
	if got := world.Count(`
		select count(*) from listing_variant_offers
		where listing_id = $1 and quantity_reserved = 0 and quantity_available > 0`, listingID); got != 1 {
		t.Fatalf("released offers = %d, want 1", got)
	}
}

func TestOrderMovesFromSellerHandoverThroughProtectedDisputeAndOperationsResolution(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001119991", "sellerflow")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession := world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	createdListing := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), uploadFiveImages(t, world)))
	listingID := createdListing.Body["id"].(string)
	wantedTitle := createdListing.Body["title"]
	world.SetListingStatus(listingID, "published")

	world.SignsUp("03002229991", "buyerflow")
	buyerSession := world.CurrentSessionToken()
	created := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(listingID, uuid.NewString()))
	providerURL, err := url.Parse(created.Body["provider_redirect_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	paid := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": providerURL.Query().Get("attempt_id"), "token": providerURL.Query().Get("token"),
	})
	orderID := paid.Body["id"].(string)
	if paid.Body["item_title"] != wantedTitle {
		t.Fatalf("order title = %v, want %v", paid.Body["item_title"], wantedTitle)
	}

	world.UseSessionToken(sellerSession)
	planned := world.Do(http.MethodPost, "/v1/me/seller/orders/"+orderID, map[string]any{
		"action": "plan_fulfilment", "method": "dropoff",
	})
	if planned.Status != http.StatusOK || planned.Body["status"] != "fulfilment_planned" {
		t.Fatalf("planned = %d %v", planned.Status, planned.Body)
	}
	if _, exposed := planned.Body["address"]; exposed {
		t.Fatalf("seller response exposed buyer address: %v", planned.Body["address"])
	}
	fulfilment := planned.Body["fulfilment"].(map[string]any)
	if _, exposed := fulfilment["delivery_code"]; exposed {
		t.Fatalf("seller response exposed delivery code: %v", fulfilment)
	}

	world.UseSessionToken(buyerSession)
	forbidden := world.Do(http.MethodGet, "/v1/maintenance/orders", nil)
	if forbidden.Status != http.StatusForbidden {
		t.Fatalf("buyer operations access = %d %v", forbidden.Status, forbidden.Body)
	}

	world.UseSessionToken(sellerSession)
	world.PromoteCurrentUserToAdmin()
	inTransit := world.Do(http.MethodPost, "/v1/maintenance/orders/"+orderID, map[string]any{"action": "mark_in_transit"})
	if inTransit.Status != http.StatusOK || inTransit.Body["status"] != "in_transit" {
		t.Fatalf("in transit = %d %v", inTransit.Status, inTransit.Body)
	}
	delivered := world.Do(http.MethodPost, "/v1/maintenance/orders/"+orderID, map[string]any{"action": "mark_delivered"})
	if delivered.Status != http.StatusOK || delivered.Body["status"] != "delivered" {
		t.Fatalf("delivered = %d %v", delivered.Status, delivered.Body)
	}

	world.UseSessionToken(buyerSession)
	buyerOrder := world.Do(http.MethodGet, "/v1/me/orders/"+orderID, nil)
	if _, visible := buyerOrder.Body["address"]; !visible {
		t.Fatalf("buyer response omitted own address: %v", buyerOrder.Body)
	}
	buyerFulfilment := buyerOrder.Body["fulfilment"].(map[string]any)
	if buyerFulfilment["delivery_code"] == nil {
		t.Fatalf("buyer response omitted delivery code: %v", buyerFulfilment)
	}
	disputed := world.Do(http.MethodPost, "/v1/me/orders/"+orderID, map[string]any{
		"action": "open_dispute", "reason": "not_as_described", "explanation": "The colour is different from the approved listing photos.",
	})
	if disputed.Status != http.StatusOK || disputed.Body["status"] != "disputed" {
		t.Fatalf("disputed = %d %v", disputed.Status, disputed.Body)
	}

	world.UseSessionToken(sellerSession)
	resolved := world.Do(http.MethodPost, "/v1/maintenance/orders/"+orderID, map[string]any{
		"action": "resolve_dispute", "resolution": "refund_buyer", "note": "Listing evidence confirms that the delivered colour was different.",
	})
	if resolved.Status != http.StatusOK || resolved.Body["status"] != "refund_pending" {
		t.Fatalf("resolved = %d %v", resolved.Status, resolved.Body)
	}
	refund := resolved.Body["refund"].(map[string]any)
	if refund["status"] != "pending" || refund["amount_paisa"] != resolved.Body["total_paisa"] {
		t.Fatalf("pending refund = %v", refund)
	}
	paidRefund := world.Do(http.MethodPost, "/v1/maintenance/refunds/"+refund["id"].(string), map[string]any{
		"action": "mark_paid", "manual_reference": "BANK-REFUND-1001", "note": "Refund sent to the buyer's nominated account.",
	})
	if paidRefund.Status != http.StatusOK || paidRefund.Body["status"] != "completed" {
		t.Fatalf("paid refund = %d %v", paidRefund.Status, paidRefund.Body)
	}
	finalOrder := world.Do(http.MethodGet, "/v1/maintenance/orders/"+orderID, nil)
	if finalOrder.Body["status"] != "refunded" {
		t.Fatalf("order after manual refund = %v", finalOrder.Body)
	}
	if got := world.Count("select count(*) from order_status_events where order_id = $1", orderID); got != 8 {
		t.Fatalf("status events = %d, want 8", got)
	}
}

func TestUncontestedDeliveryCompletesAfterTheProtectedInspectionWindow(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001119992", "sellerexpiry")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession := world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	createdListing := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), uploadFiveImages(t, world)))
	listingID := createdListing.Body["id"].(string)
	world.SetListingStatus(listingID, "published")

	world.SignsUp("03002229992", "buyerexpiry")
	buyerSession := world.CurrentSessionToken()
	created := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(listingID, uuid.NewString()))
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

	world.Clock.Advance(47 * time.Hour)
	if err := world.Orders.CompleteInspectionWindows(t.Context(), 100); err != nil {
		t.Fatal(err)
	}
	world.UseSessionToken(buyerSession)
	stillProtected := world.Do(http.MethodGet, "/v1/me/orders/"+orderID, nil)
	if stillProtected.Body["status"] != "delivered" {
		t.Fatalf("order completed before 48 hours: %v", stillProtected.Body)
	}

	world.Clock.Advance(2 * time.Hour)
	if err := world.Orders.CompleteInspectionWindows(t.Context(), 100); err != nil {
		t.Fatal(err)
	}
	completed := world.Do(http.MethodGet, "/v1/me/orders/"+orderID, nil)
	if completed.Body["status"] != "completed" {
		t.Fatalf("order after inspection window = %v", completed.Body)
	}
	review := world.Do(http.MethodPost, "/v1/me/orders/"+orderID+"/review", map[string]any{
		"rating": 5, "comment": "Exactly as described and carefully packed.", "anonymous": false,
	})
	if review.Status != http.StatusCreated || review.Body["status"] != "published" {
		t.Fatalf("verified review = %d %v", review.Status, review.Body)
	}
	duplicate := world.Do(http.MethodPost, "/v1/me/orders/"+orderID+"/review", map[string]any{
		"rating": 4, "comment": "A duplicate review must not be accepted.", "anonymous": true,
	})
	if duplicate.Status != http.StatusConflict {
		t.Fatalf("duplicate review = %d %v", duplicate.Status, duplicate.Body)
	}
	profile := world.DoAnonymously(http.MethodGet, "/v1/sellers/sellerexpiry", nil)
	reputation := profile.Body["reputation"].(map[string]any)
	if profile.Status != http.StatusOK || reputation["review_count"] != float64(1) || reputation["average_rating"] != float64(5) {
		t.Fatalf("public seller reputation = %d %v", profile.Status, profile.Body)
	}

	world.UseSessionToken(sellerSession)
	summary := world.Do(http.MethodGet, "/v1/me/seller/payments", nil)
	if summary.Status != http.StatusOK || summary.Body["available_paisa"] != paid.Body["item_price_paisa"] {
		t.Fatalf("released seller earnings = %d %v", summary.Status, summary.Body)
	}
	destination := world.Do(http.MethodPut, "/v1/me/payout-destination", testdata.BankDestination())
	if destination.Status != http.StatusOK {
		t.Fatalf("payout destination = %d %v", destination.Status, destination.Body)
	}
	payout := world.Do(http.MethodPost, "/v1/me/seller/payouts", map[string]any{"amount_paisa": summary.Body["available_paisa"]})
	if payout.Status != http.StatusCreated || payout.Body["status"] != "requested" {
		t.Fatalf("payout request = %d %v", payout.Status, payout.Body)
	}
	paidPayout := world.Do(http.MethodPost, "/v1/maintenance/payouts/"+payout.Body["id"].(string), map[string]any{
		"action": "mark_paid", "manual_reference": "RAAST-PAYOUT-2001", "note": "Seller payout completed manually.",
	})
	if paidPayout.Status != http.StatusOK || paidPayout.Body["status"] != "paid" {
		t.Fatalf("paid payout = %d %v", paidPayout.Status, paidPayout.Body)
	}
	finalSummary := world.Do(http.MethodGet, "/v1/me/seller/payments", nil)
	if finalSummary.Body["available_paisa"] != float64(0) || finalSummary.Body["paid_paisa"] != paid.Body["item_price_paisa"] {
		t.Fatalf("seller balance after payout = %v", finalSummary.Body)
	}
	hidden := world.Do(http.MethodPost, "/v1/maintenance/reviews/"+review.Body["id"].(string), map[string]any{
		"action": "hide", "note": "Hidden during the review moderation journey.",
	})
	if hidden.Status != http.StatusOK || hidden.Body["status"] != "hidden" {
		t.Fatalf("hidden review = %d %v", hidden.Status, hidden.Body)
	}
	profileAfterHide := world.DoAnonymously(http.MethodGet, "/v1/sellers/sellerexpiry", nil)
	if profileAfterHide.Body["reputation"].(map[string]any)["review_count"] != float64(0) || len(profileAfterHide.Body["reviews"].([]any)) != 0 {
		t.Fatalf("hidden review remained public: %v", profileAfterHide.Body)
	}
}

func TestCODRequiresPrepaidHistoryAndTracksCollectionAndReturn(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001119993", "sellercod")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession := world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	categoryID := category["id"].(string)
	prepaidListing := createPublishedCheckoutListing(t, world, categoryID)

	world.SignsUp("03002229993", "buyercod")
	buyerSession := world.CurrentSessionToken()
	beforeHistory := checkoutRequest(prepaidListing, uuid.NewString())
	beforeHistory["payment_method"] = "cod"
	refused := world.Do(http.MethodPost, "/v1/me/orders", beforeHistory)
	if refused.Status != http.StatusUnprocessableEntity || world.Count("select count(*) from orders") != 0 {
		t.Fatalf("COD before prepaid history = %d %v", refused.Status, refused.Body)
	}

	prepaid := world.Do(http.MethodPost, "/v1/me/orders", checkoutRequest(prepaidListing, uuid.NewString()))
	paid := confirmHostedOrder(t, world, prepaid)
	prepaidOrderID := paid.Body["id"].(string)
	world.UseSessionToken(sellerSession)
	world.Do(http.MethodPost, "/v1/me/seller/orders/"+prepaidOrderID, map[string]any{"action": "plan_fulfilment", "method": "dropoff"})
	world.PromoteCurrentUserToAdmin()
	world.Do(http.MethodPost, "/v1/maintenance/orders/"+prepaidOrderID, map[string]any{"action": "mark_in_transit"})
	world.Do(http.MethodPost, "/v1/maintenance/orders/"+prepaidOrderID, map[string]any{"action": "mark_delivered"})
	world.UseSessionToken(buyerSession)
	completed := world.Do(http.MethodPost, "/v1/me/orders/"+prepaidOrderID, map[string]any{"action": "accept_delivery"})
	if completed.Status != http.StatusOK || completed.Body["status"] != "completed" {
		t.Fatalf("completed prepaid order = %d %v", completed.Status, completed.Body)
	}
	account := world.Do(http.MethodGet, "/v1/me", nil)
	if !account.Body["verification"].(map[string]any)["cod_eligible"].(bool) {
		t.Fatalf("COD did not unlock after prepaid completion: %v", account.Body)
	}

	world.UseSessionToken(sellerSession)
	codListing := createPublishedCheckoutListing(t, world, categoryID)
	world.UseSessionToken(buyerSession)
	option := world.Do(http.MethodGet, "/v1/me/checkout/cod-option?listing_id="+codListing, nil)
	if option.Status != http.StatusOK || option.Body["eligible"] != true || option.Body["advance_paisa"] != float64(25_000) {
		t.Fatalf("COD option = %d %v", option.Status, option.Body)
	}
	codRequest := checkoutRequest(codListing, uuid.NewString())
	codRequest["payment_method"] = "cod"
	pendingCOD := world.Do(http.MethodPost, "/v1/me/orders", codRequest)
	confirmedCOD := confirmHostedOrder(t, world, pendingCOD)
	codOrderID := confirmedCOD.Body["id"].(string)
	cod := confirmedCOD.Body["cod"].(map[string]any)
	if confirmedCOD.Body["status"] != "cod_confirmed" || cod["status"] != "confirmed" ||
		cod["advance_paisa"] != float64(25_000) || cod["amount_due_paisa"] != float64(1_317_500) {
		t.Fatalf("confirmed COD order = %v", confirmedCOD.Body)
	}
	if got := world.Count("select count(*) from seller_earnings where order_id = $1", codOrderID); got != 0 {
		t.Fatalf("seller earning existed before COD collection: %d", got)
	}

	world.UseSessionToken(sellerSession)
	planned := world.Do(http.MethodPost, "/v1/me/seller/orders/"+codOrderID, map[string]any{"action": "plan_fulfilment", "method": "dropoff"})
	if planned.Body["status"] != "fulfilment_planned" {
		t.Fatalf("COD fulfilment plan = %v", planned.Body)
	}
	world.Do(http.MethodPost, "/v1/maintenance/orders/"+codOrderID, map[string]any{"action": "mark_in_transit"})
	prematureDelivery := world.Do(http.MethodPost, "/v1/maintenance/orders/"+codOrderID, map[string]any{"action": "mark_delivered"})
	if prematureDelivery.Status != http.StatusConflict {
		t.Fatalf("delivery before COD collection = %d %v", prematureDelivery.Status, prematureDelivery.Body)
	}
	collected := world.Do(http.MethodPost, "/v1/maintenance/orders/"+codOrderID, map[string]any{"action": "record_cod_collection", "collection_reference": "LEOPARDS-COD-9271"})
	if collected.Status != http.StatusOK || collected.Body["cod"].(map[string]any)["status"] != "collected" {
		t.Fatalf("COD collection = %d %v", collected.Status, collected.Body)
	}
	if got := world.Count("select count(*) from seller_earnings where order_id = $1 and status = 'held'", codOrderID); got != 1 {
		t.Fatalf("held earning after collection = %d, want 1", got)
	}
	delivered := world.Do(http.MethodPost, "/v1/maintenance/orders/"+codOrderID, map[string]any{"action": "mark_delivered"})
	if delivered.Status != http.StatusOK || delivered.Body["status"] != "delivered" {
		t.Fatalf("COD delivered = %d %v", delivered.Status, delivered.Body)
	}

	returnedListing := createPublishedCheckoutListing(t, world, categoryID)
	world.UseSessionToken(buyerSession)
	returnRequest := checkoutRequest(returnedListing, uuid.NewString())
	returnRequest["payment_method"] = "cod"
	returnOrder := confirmHostedOrder(t, world, world.Do(http.MethodPost, "/v1/me/orders", returnRequest))
	returnOrderID := returnOrder.Body["id"].(string)
	world.UseSessionToken(sellerSession)
	world.Do(http.MethodPost, "/v1/me/seller/orders/"+returnOrderID, map[string]any{"action": "plan_fulfilment", "method": "dropoff"})
	world.Do(http.MethodPost, "/v1/maintenance/orders/"+returnOrderID, map[string]any{"action": "mark_in_transit"})
	returned := world.Do(http.MethodPost, "/v1/maintenance/orders/"+returnOrderID, map[string]any{"action": "mark_returned", "return_reason": "Buyer was unavailable after three delivery attempts."})
	if returned.Status != http.StatusOK || returned.Body["status"] != "returned" || returned.Body["cod"].(map[string]any)["status"] != "returned" {
		t.Fatalf("COD return = %d %v", returned.Status, returned.Body)
	}
	if got := world.Count("select count(*) from listings where id = $1 and status = 'published'", returnedListing); got != 1 {
		t.Fatalf("returned inventory was not republished: %d", got)
	}
}

func createPublishedCheckoutListing(t *testing.T, world *testdata.World, categoryID string) string {
	t.Helper()
	draft := validListingBody(categoryID, uploadFiveImages(t, world))
	draft["cod_enabled"] = true
	created := world.Do(http.MethodPost, "/v1/me/listings", draft)
	if created.Status != http.StatusCreated {
		t.Fatalf("create checkout listing = %d %v", created.Status, created.Body)
	}
	listingID := created.Body["id"].(string)
	world.SetListingStatus(listingID, "published")
	return listingID
}

func confirmHostedOrder(t *testing.T, world *testdata.World, created testdata.Response) testdata.Response {
	t.Helper()
	providerURL, err := url.Parse(created.Body["provider_redirect_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	confirmed := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": providerURL.Query().Get("attempt_id"), "token": providerURL.Query().Get("token"),
	})
	if confirmed.Status != http.StatusOK {
		t.Fatalf("confirm hosted order = %d %v", confirmed.Status, confirmed.Body)
	}
	return confirmed
}

func checkoutWorld(t *testing.T) (*testdata.World, string) {
	t.Helper()
	world := testdata.NewWorld(t)
	world.SignsUp("03001110000", "sellernoor2")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	created := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), uploadFiveImages(t, world)))
	listingID := created.Body["id"].(string)
	world.SetListingStatus(listingID, "published")
	world.SignsUp("03002220000", "buyerayla2")
	return world, listingID
}

func checkoutRequest(listingID, idempotencyKey string) map[string]any {
	return map[string]any{
		"listing_id": listingID, "idempotency_key": idempotencyKey,
		"payment_method": "card", "delivery_method": "home_delivery",
		"address": map[string]any{
			"first_name": "Ayesha", "last_name": "Khan", "line": "House 18, Gulberg III",
			"city": "lahore", "landmark": "Liberty Market", "phone": "0300 1234567",
		},
	}
}
