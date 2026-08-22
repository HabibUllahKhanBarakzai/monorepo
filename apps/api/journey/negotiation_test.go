package journey

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestBuyerAndSellerNegotiateAnAuthoritativeCheckoutPrice(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001117771", "offerseller")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession := world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	listingDraft := validListingBody(category["id"].(string), uploadFiveImages(t, world))
	listingDraft["inventory_mode"] = "one_of_one"
	listingDraft["quantity"] = 1
	listing := world.Do(http.MethodPost, "/v1/me/listings", listingDraft)
	listingID := listing.Body["id"].(string)
	listPrice := int64(listing.Body["price_pkr"].(float64))
	world.SetListingStatus(listingID, "published")

	world.SignsUp("03002227771", "offerbuyer")
	buyerSession := world.CurrentSessionToken()
	started := world.Do(http.MethodPost, "/v1/me/negotiations", map[string]any{
		"listing_id": listingID, "amount_pkr": listPrice - 3_000,
	})
	if started.Status != http.StatusCreated || started.Body["status"] != "active" {
		t.Fatalf("start negotiation = %d %v", started.Status, started.Body)
	}
	negotiationID := started.Body["id"].(string)
	initial := started.Body["proposals"].([]any)[0].(map[string]any)

	duplicate := world.Do(http.MethodPost, "/v1/me/negotiations", map[string]any{
		"listing_id": listingID, "amount_pkr": listPrice - 2_500,
	})
	if duplicate.Status != http.StatusConflict {
		t.Fatalf("duplicate negotiation = %d %v", duplicate.Status, duplicate.Body)
	}

	world.UseSessionToken(sellerSession)
	sellerQueue := world.Do(http.MethodGet, "/v1/me/seller/negotiations", nil)
	if sellerQueue.Status != http.StatusOK || len(sellerQueue.Body["negotiations"].([]any)) != 1 {
		t.Fatalf("seller queue = %d %v", sellerQueue.Status, sellerQueue.Body)
	}
	counterAmount := listPrice - 1_000
	countered := world.Do(http.MethodPost, "/v1/me/seller/negotiations/"+negotiationID+"/actions", map[string]any{
		"action": "counter", "expected_offer_id": initial["id"], "amount_pkr": counterAmount,
	})
	if countered.Status != http.StatusOK {
		t.Fatalf("counter = %d %v", countered.Status, countered.Body)
	}
	proposals := countered.Body["proposals"].([]any)
	if len(proposals) != 2 || proposals[0].(map[string]any)["status"] != "superseded" {
		t.Fatalf("counter history = %v", proposals)
	}
	counter := proposals[1].(map[string]any)

	world.UseSessionToken(buyerSession)
	accepted := world.Do(http.MethodPost, "/v1/me/negotiations/"+negotiationID+"/actions", map[string]any{
		"action": "accept", "expected_offer_id": counter["id"],
	})
	if accepted.Status != http.StatusOK || accepted.Body["status"] != "accepted" {
		t.Fatalf("accept = %d %v", accepted.Status, accepted.Body)
	}
	acceptedOfferID := accepted.Body["accepted_offer_id"].(string)

	draft := checkoutRequest(listingID, uuid.NewString())
	draft["accepted_offer_id"] = acceptedOfferID
	created := world.Do(http.MethodPost, "/v1/me/orders", draft)
	if created.Status != http.StatusCreated {
		t.Fatalf("negotiated checkout = %d %v", created.Status, created.Body)
	}
	if got := int64(created.Body["item_price_paisa"].(float64)); got != counterAmount*100 {
		t.Fatalf("negotiated item price = %d, want %d", got, counterAmount*100)
	}
	if created.Body["negotiation_offer_id"] != acceptedOfferID {
		t.Fatalf("order offer = %v, want %s", created.Body["negotiation_offer_id"], acceptedOfferID)
	}

	providerURL, err := url.Parse(created.Body["provider_redirect_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	paid := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": providerURL.Query().Get("attempt_id"), "token": providerURL.Query().Get("token"),
	})
	if paid.Status != http.StatusOK || paid.Body["status"] != "paid" {
		t.Fatalf("pay negotiated order = %d %v", paid.Status, paid.Body)
	}
	thread := world.Do(http.MethodGet, "/v1/me/negotiations/"+negotiationID, nil)
	if thread.Status != http.StatusOK || thread.Body["status"] != "purchased" {
		t.Fatalf("purchased negotiation = %d %v", thread.Status, thread.Body)
	}
}

func TestNegotiationRejectsWrongActorsStaleActionsAndExpiredOffers(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001117772", "expireseller")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession := world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	listing := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), uploadFiveImages(t, world)))
	listingID := listing.Body["id"].(string)
	listPrice := int64(listing.Body["price_pkr"].(float64))
	world.SetListingStatus(listingID, "published")

	world.SignsUp("03002227772", "expirebuyer")
	buyerSession := world.CurrentSessionToken()
	tooHigh := world.Do(http.MethodPost, "/v1/me/negotiations", map[string]any{
		"listing_id": listingID, "amount_pkr": listPrice,
	})
	if tooHigh.Status != http.StatusUnprocessableEntity {
		t.Fatalf("full-price offer = %d %v", tooHigh.Status, tooHigh.Body)
	}
	started := world.Do(http.MethodPost, "/v1/me/negotiations", map[string]any{
		"listing_id": listingID, "amount_pkr": listPrice - 2_000,
	})
	negotiationID := started.Body["id"].(string)
	proposal := started.Body["proposals"].([]any)[0].(map[string]any)

	acceptOwn := world.Do(http.MethodPost, "/v1/me/negotiations/"+negotiationID+"/actions", map[string]any{
		"action": "accept", "expected_offer_id": proposal["id"],
	})
	if acceptOwn.Status != http.StatusConflict {
		t.Fatalf("buyer accepted own proposal = %d %v", acceptOwn.Status, acceptOwn.Body)
	}

	world.UseSessionToken(sellerSession)
	stale := world.Do(http.MethodPost, "/v1/me/seller/negotiations/"+negotiationID+"/actions", map[string]any{
		"action": "accept", "expected_offer_id": uuid.NewString(),
	})
	if stale.Status != http.StatusConflict {
		t.Fatalf("stale accept = %d %v", stale.Status, stale.Body)
	}

	world.Clock.Advance(49 * time.Hour)
	expired := world.Do(http.MethodPost, "/v1/me/seller/negotiations/"+negotiationID+"/actions", map[string]any{
		"action": "accept", "expected_offer_id": proposal["id"],
	})
	if expired.Status != http.StatusConflict {
		t.Fatalf("expired accept = %d %v", expired.Status, expired.Body)
	}
	world.UseSessionToken(buyerSession)
	thread := world.Do(http.MethodGet, "/v1/me/negotiations/"+negotiationID, nil)
	if thread.Status != http.StatusOK || thread.Body["status"] != "expired" {
		t.Fatalf("expired thread = %d %v", thread.Status, thread.Body)
	}
}

func TestPaidBuyerClosesCompetingOffersAfterReservationOnlyPausesThem(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001117773", "competeseller")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	sellerSession := world.CurrentSessionToken()
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	listingDraft := validListingBody(category["id"].(string), uploadFiveImages(t, world))
	listingDraft["inventory_mode"] = "one_of_one"
	listingDraft["quantity"] = 1
	listing := world.Do(http.MethodPost, "/v1/me/listings", listingDraft)
	listingID := listing.Body["id"].(string)
	listPrice := int64(listing.Body["price_pkr"].(float64))
	world.SetListingStatus(listingID, "published")

	world.SignsUp("03002227773", "firstbuyer")
	firstSession := world.CurrentSessionToken()
	first := world.Do(http.MethodPost, "/v1/me/negotiations", map[string]any{
		"listing_id": listingID, "amount_pkr": listPrice - 1_500,
	})
	firstID := first.Body["id"].(string)
	firstProposal := first.Body["proposals"].([]any)[0].(map[string]any)

	world.UseSessionToken(sellerSession)
	notifications := world.Do(http.MethodGet, "/v1/me/notifications", nil)
	if notifications.Status != http.StatusOK || int64(notifications.Body["unread_count"].(float64)) != 1 {
		t.Fatalf("seller offer notification = %d %v", notifications.Status, notifications.Body)
	}
	sellerNotices := notifications.Body["notifications"].([]any)
	notificationID := sellerNotices[0].(map[string]any)["id"].(string)
	marked := world.Do(http.MethodPost, "/v1/me/notifications/"+notificationID+"/read", nil)
	if marked.Status != http.StatusOK || marked.Body["read_at"] == nil {
		t.Fatalf("mark notification read = %d %v", marked.Status, marked.Body)
	}
	unread := world.Do(http.MethodGet, "/v1/me/notifications/unread-count", nil)
	if unread.Status != http.StatusOK || int64(unread.Body["unread_count"].(float64)) != 0 {
		t.Fatalf("unread after mark = %d %v", unread.Status, unread.Body)
	}
	accepted := world.Do(http.MethodPost, "/v1/me/seller/negotiations/"+firstID+"/actions", map[string]any{
		"action": "accept", "expected_offer_id": firstProposal["id"],
	})
	acceptedOfferID := accepted.Body["accepted_offer_id"].(string)

	world.SignsUp("03003337773", "secondbuyer")
	secondSession := world.CurrentSessionToken()
	second := world.Do(http.MethodPost, "/v1/me/negotiations", map[string]any{
		"listing_id": listingID, "amount_pkr": listPrice - 2_000,
	})
	secondID := second.Body["id"].(string)
	secondProposal := second.Body["proposals"].([]any)[0].(map[string]any)

	world.UseSessionToken(firstSession)
	draft := checkoutRequest(listingID, uuid.NewString())
	draft["accepted_offer_id"] = acceptedOfferID
	created := world.Do(http.MethodPost, "/v1/me/orders", draft)
	if created.Status != http.StatusCreated {
		t.Fatalf("reserve accepted checkout = %d %v", created.Status, created.Body)
	}

	world.UseSessionToken(sellerSession)
	paused := world.Do(http.MethodPost, "/v1/me/seller/negotiations/"+secondID+"/actions", map[string]any{
		"action": "accept", "expected_offer_id": secondProposal["id"],
	})
	if paused.Status != http.StatusConflict {
		t.Fatalf("competing action while reserved = %d %v", paused.Status, paused.Body)
	}
	stillActive := world.Do(http.MethodGet, "/v1/me/seller/negotiations/"+secondID, nil)
	if stillActive.Body["status"] != "active" || stillActive.Body["listing_available"] != false {
		t.Fatalf("paused conversation = %v", stillActive.Body)
	}

	providerURL, err := url.Parse(created.Body["provider_redirect_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	paid := world.DoAnonymously(http.MethodPost, "/v1/payment-provider/demo/confirm", map[string]any{
		"attempt_id": providerURL.Query().Get("attempt_id"), "token": providerURL.Query().Get("token"),
	})
	if paid.Status != http.StatusOK {
		t.Fatalf("pay first checkout = %d %v", paid.Status, paid.Body)
	}

	world.UseSessionToken(secondSession)
	closed := world.Do(http.MethodGet, "/v1/me/negotiations/"+secondID, nil)
	if closed.Body["status"] != "unavailable" || closed.Body["listing_available"] != false {
		t.Fatalf("closed competing conversation = %v", closed.Body)
	}
	buyerNotices := world.Do(http.MethodGet, "/v1/me/notifications", nil)
	items := buyerNotices.Body["notifications"].([]any)
	if len(items) < 1 || items[0].(map[string]any)["kind"] != "competing_offer_closed" {
		t.Fatalf("competing buyer notification = %v", buyerNotices.Body)
	}
}
