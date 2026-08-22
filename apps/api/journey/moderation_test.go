package journey

import (
	"net/http"
	"testing"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestAdminReviewsRejectsAndApprovesASellerListing(t *testing.T) {
	world := testdata.NewWorld(t)
	const sellerPhone = "03006666666"
	const adminPhone = "03007777777"

	world.SignsUp(sellerPhone, "seller.sana")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categoryResponse := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categoryResponse.Body["categories"].([]any)[0].(map[string]any)
	body := validListingBody(category["id"].(string), uploadFiveImages(t, world))
	created := world.Do(http.MethodPost, "/v1/me/listings", body)
	if created.Status != http.StatusCreated {
		t.Fatalf("create listing returned %d: %v", created.Status, created.Body)
	}
	listingID := created.Body["id"].(string)
	submitted := world.Do(http.MethodPost, "/v1/me/listings/"+listingID+"/actions", map[string]any{"action": "submit"})
	if submitted.Status != http.StatusOK {
		t.Fatalf("submit listing returned %d: %v", submitted.Status, submitted.Body)
	}
	sellerSession := world.CurrentSessionToken()

	forbidden := world.Do(http.MethodGet, "/v1/moderation/listings", nil)
	if forbidden.Status != http.StatusForbidden {
		t.Fatalf("seller moderation queue returned %d, want forbidden", forbidden.Status)
	}

	admin := world.SignsUp(adminPhone, "reviewer.ayla")
	world.PromoteCurrentUserToAdmin()
	adminSession := world.CurrentSessionToken()
	adminSelf := world.Do(http.MethodGet, "/v1/me", nil)
	if admin.Status != http.StatusOK || adminSelf.Body["staff_role"] != "admin" {
		t.Fatalf("admin identity = %v / %v", admin.Body, adminSelf.Body)
	}

	queue := world.Do(http.MethodGet, "/v1/moderation/listings", nil)
	if queue.Status != http.StatusOK {
		t.Fatalf("moderation queue returned %d: %v", queue.Status, queue.Body)
	}
	queued := queue.Body["listings"].([]any)
	if len(queued) != 1 || queued[0].(map[string]any)["id"] != listingID {
		t.Fatalf("moderation queue = %v, want listing %s", queued, listingID)
	}

	review := world.Do(http.MethodGet, "/v1/moderation/listings/"+listingID, nil)
	if review.Status != http.StatusOK || review.Body["seller_handle"] != "seller.sana" {
		t.Fatalf("moderation detail returned %d: %v", review.Status, review.Body)
	}
	listing := review.Body["listing"].(map[string]any)
	if len(listing["media"].([]any)) != 5 || listing["status"] != "pending_moderation" {
		t.Fatalf("moderation listing = %v", listing)
	}

	missingNote := world.Do(http.MethodPost, "/v1/moderation/listings/"+listingID+"/actions", map[string]any{
		"decision": "reject", "note": "",
	})
	if missingNote.Status != http.StatusUnprocessableEntity || len(missingNote.ProblemFields()) != 1 || missingNote.ProblemFields()[0] != "note" {
		t.Fatalf("missing rejection note returned %d: %v", missingNote.Status, missingNote.Body)
	}

	const rejectionNote = "Add a clear close-up photo of the fabric label."
	rejected := world.Do(http.MethodPost, "/v1/moderation/listings/"+listingID+"/actions", map[string]any{
		"decision": "reject", "note": rejectionNote,
	})
	if rejected.Status != http.StatusOK || rejected.Body["status"] != "rejected" || rejected.Body["moderation_note"] != rejectionNote {
		t.Fatalf("reject listing returned %d: %v", rejected.Status, rejected.Body)
	}
	duplicate := world.Do(http.MethodPost, "/v1/moderation/listings/"+listingID+"/actions", map[string]any{
		"decision": "approve", "note": "",
	})
	if duplicate.Status != http.StatusConflict {
		t.Fatalf("duplicate review returned %d, want conflict: %v", duplicate.Status, duplicate.Body)
	}

	world.UseSessionToken(sellerSession)
	sellerView := world.Do(http.MethodGet, "/v1/me/listings/"+listingID, nil)
	if sellerView.Body["status"] != "rejected" || sellerView.Body["moderation_note"] != rejectionNote {
		t.Fatalf("seller rejection view = %v", sellerView.Body)
	}
	resubmitted := world.Do(http.MethodPost, "/v1/me/listings/"+listingID+"/actions", map[string]any{"action": "submit"})
	if resubmitted.Status != http.StatusOK || resubmitted.Body["status"] != "pending_moderation" || resubmitted.Body["moderation_note"] != nil {
		t.Fatalf("resubmit listing returned %d: %v", resubmitted.Status, resubmitted.Body)
	}

	world.UseSessionToken(adminSession)
	approved := world.Do(http.MethodPost, "/v1/moderation/listings/"+listingID+"/actions", map[string]any{
		"decision": "approve", "note": "this is ignored",
	})
	if approved.Status != http.StatusOK || approved.Body["status"] != "published" || approved.Body["moderation_note"] != nil {
		t.Fatalf("approve listing returned %d: %v", approved.Status, approved.Body)
	}
	public := world.DoAnonymously(http.MethodGet, "/v1/listings/"+listingID, nil)
	if public.Status != http.StatusOK || public.Body["status"] != "published" {
		t.Fatalf("approved listing was not public: %d %v", public.Status, public.Body)
	}
	seller := public.Body["seller"].(map[string]any)
	if seller["handle"] != "seller.sana" || seller["kind"] != "solo" {
		t.Fatalf("public seller context = %v", seller)
	}
	catalogue := world.DoAnonymously(http.MethodGet, "/v1/listings?q=emerald&category="+public.Body["category_slug"].(string)+"&city=lahore&condition=like_new&min_price=12000&max_price=13000", nil)
	if catalogue.Status != http.StatusOK {
		t.Fatalf("catalogue returned %d: %v", catalogue.Status, catalogue.Body)
	}
	publicListings := catalogue.Body["listings"].([]any)
	if len(publicListings) != 1 || publicListings[0].(map[string]any)["id"] != listingID {
		t.Fatalf("filtered catalogue = %v, want listing %s", publicListings, listingID)
	}
	invalidRange := world.DoAnonymously(http.MethodGet, "/v1/listings?min_price=2000&max_price=1000", nil)
	if invalidRange.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid catalogue range returned %d: %v", invalidRange.Status, invalidRange.Body)
	}
	world.Model.QueueJSON(`{"query":"silk formal under 13k in Lahore","summary":"A silk formal in Lahore within budget.","search_text":"silk formal","category_slug":null,"city":"lahore","condition":"like_new","min_price_pkr":null,"max_price_pkr":13000,"size":null,"color":null,"occasion":"formal","understood":[]}`)
	aiSearch := world.DoAnonymously(http.MethodPost, "/v1/listing-search/interpretations", map[string]any{
		"query": "silk formal under 13k in Lahore",
	})
	if aiSearch.Status != http.StatusOK || aiSearch.Body["degraded"] != false {
		t.Fatalf("AI marketplace search returned %d: %v", aiSearch.Status, aiSearch.Body)
	}
	aiListings := aiSearch.Body["listings"].([]any)
	if len(aiListings) != 1 || aiListings[0].(map[string]any)["id"] != listingID {
		t.Fatalf("AI marketplace results = %v, want listing %s", aiListings, listingID)
	}
	if got := world.Count(`
		select count(*)
		from listing_status_events e
		join users actor on actor.id = e.actor_user_id and actor.staff_role = 'admin'
		where e.listing_id = $1 and e.to_status in ('rejected', 'published')`, listingID); got != 2 {
		t.Fatalf("staff moderation events = %d, want 2", got)
	}
}
