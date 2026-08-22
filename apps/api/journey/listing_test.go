package journey

import (
	"errors"
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestSellerCreatesEditsAndSubmitsATrackedInventoryListing(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	mediaIDs := uploadFiveImages(t, world)
	body := validListingBody(category["id"].(string), mediaIDs)

	created := world.Do(http.MethodPost, "/v1/me/listings", body)
	if created.Status != http.StatusCreated {
		t.Fatalf("create listing returned %d: %v", created.Status, created.Body)
	}
	if created.Body["inventory_mode"] != "tracked" || created.Body["quantity_total"] != float64(12) {
		t.Fatalf("inventory = %v/%v, want tracked/12", created.Body["inventory_mode"], created.Body["quantity_total"])
	}
	listingID := created.Body["id"].(string)
	if got := world.Count(`
		select count(*)
		from listings l
		join product_variants pv on pv.product_id = l.product_id and pv.is_default
		join products p on p.id = l.product_id
		join category_product_types cpt
		  on cpt.category_id = p.category_id
		 and cpt.product_type_id = p.product_type_id
		where l.id = $1`, listingID); got != 1 {
		t.Fatalf("catalogue aggregate rows = %d, want 1", got)
	}
	if got := world.Count(`
		select count(*) from listing_variant_offers
		where listing_id = $1 and inventory_mode = 'tracked'
		  and quantity_total = 12 and quantity_available = 12`, listingID); got != 1 {
		t.Fatalf("tracked inventory rows = %d, want 1", got)
	}
	if got := world.Count(`
		select count(*)
		from listings l
		join product_attribute_values pav on pav.product_id = l.product_id
		join attribute_definitions a on a.id = pav.attribute_id
		where l.id = $1 and a.key in ('construction', 'material')`, listingID); got != 2 {
		t.Fatalf("product attribute rows = %d, want 2", got)
	}
	if got := world.Count(`
		select count(*)
		from listings l
		join product_variants pv on pv.product_id = l.product_id and pv.is_default
		join variant_attribute_values vav on vav.variant_id = pv.id
		join attribute_definitions a on a.id = vav.attribute_id
		where l.id = $1 and a.key = 'color'`, listingID); got != 1 {
		t.Fatalf("variant attribute rows = %d, want 1", got)
	}

	body["title"] = "Edited silk formal suit"
	body["expected_version"] = created.Body["version"]
	updated := world.Do(http.MethodPatch, "/v1/me/listings/"+created.Body["id"].(string), body)
	if updated.Status != http.StatusOK || updated.Body["title"] != "Edited silk formal suit" {
		t.Fatalf("update listing returned %d: %v", updated.Status, updated.Body)
	}
	body["expected_version"] = updated.Body["version"]

	submitted := world.Do(http.MethodPost, "/v1/me/listings/"+created.Body["id"].(string)+"/actions", map[string]any{"action": "submit"})
	if submitted.Status != http.StatusOK || submitted.Body["status"] != "pending_moderation" {
		t.Fatalf("submit listing returned %d: %v", submitted.Status, submitted.Body)
	}
	updateDuringReview := world.Do(http.MethodPatch, "/v1/me/listings/"+listingID, body)
	if updateDuringReview.Status != http.StatusConflict {
		t.Fatalf("update during review returned %d, want conflict: %v", updateDuringReview.Status, updateDuringReview.Body)
	}
	private := world.DoAnonymously(http.MethodGet, "/v1/listings/"+listingID, nil)
	if private.Status != http.StatusNotFound {
		t.Fatalf("pending listing was buyer-visible: %d", private.Status)
	}
	world.SetListingStatus(listingID, "published")
	public := world.DoAnonymously(http.MethodGet, "/v1/listings/"+listingID, nil)
	if public.Status != http.StatusOK || public.Body["status"] != "published" || public.Body["quantity_available"] != float64(12) {
		t.Fatalf("public listing returned %d: %v", public.Status, public.Body)
	}
	listed := world.Do(http.MethodGet, "/v1/me/listings", nil)
	if len(listed.Body["listings"].([]any)) != 1 {
		t.Fatalf("listing workspace = %v", listed.Body)
	}
}

func TestOneOfOneListingGetsDefaultVariantAndDedicatedInventory(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03004444444", "zara")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	body := validListingBody(category["id"].(string), nil)
	body["inventory_mode"] = "one_of_one"
	body["quantity"] = 1

	created := world.Do(http.MethodPost, "/v1/me/listings", body)
	if created.Status != http.StatusCreated {
		t.Fatalf("create one-of-one listing returned %d: %v", created.Status, created.Body)
	}
	if got := world.Count(`
		select count(*)
		from listings l
		join product_variants pv on pv.product_id = l.product_id and pv.is_default
		join listing_variant_offers i on i.listing_id = l.id and i.variant_id = pv.id
		where l.id = $1 and i.inventory_mode = 'one_of_one'
		  and i.quantity_total = 1 and i.quantity_available = 1`, created.Body["id"]); got != 1 {
		t.Fatalf("one-of-one aggregate rows = %d, want 1", got)
	}
}

func TestSellerCreatesAProductWithMultiplePurchasableVariants(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03005555555", "maha")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	body := validListingBody(category["id"].(string), nil)
	attributes := body["attributes"].(map[string]any)
	delete(attributes, "color")
	body["variants"] = []map[string]any{
		{
			"name": "Emerald / Small", "inventory_mode": "tracked", "quantity": 3,
			"price_pkr": 12500, "attributes": map[string]any{"color": "emerald", "size": "S"},
		},
		{
			"name": "Emerald / Medium", "inventory_mode": "tracked", "quantity": 5,
			"price_pkr": 13000, "attributes": map[string]any{"color": "emerald", "size": "M"},
		},
	}

	created := world.Do(http.MethodPost, "/v1/me/listings", body)
	if created.Status != http.StatusCreated {
		t.Fatalf("create multi-variant listing returned %d: %v", created.Status, created.Body)
	}
	variants := created.Body["variants"].([]any)
	if len(variants) != 2 || created.Body["quantity_total"] != float64(8) {
		t.Fatalf("variants/stock = %v/%v, want 2/8", len(variants), created.Body["quantity_total"])
	}
	if got := world.Count(`
		select count(*)
		from listing_variant_offers o
		join product_variants pv on pv.id = o.variant_id
		where o.listing_id = $1 and o.product_id = pv.product_id`, created.Body["id"]); got != 2 {
		t.Fatalf("variant offer rows = %d, want 2", got)
	}
}

func TestSubmissionRequiresFivePhotos(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03002222222", "ayla")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	mediaIDs := uploadFiveImages(t, world)[:4]
	created := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), mediaIDs))
	refused := world.Do(http.MethodPost, "/v1/me/listings/"+created.Body["id"].(string)+"/actions", map[string]any{"action": "submit"})
	if refused.Status != http.StatusUnprocessableEntity || len(refused.Problems()) == 0 {
		t.Fatalf("submit with four photos returned %d: %v", refused.Status, refused.Body)
	}
}

func TestTrackedInventoryCannotOversellUnderConcurrency(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03003333333", "noor")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	body := validListingBody(category["id"].(string), uploadFiveImages(t, world))
	body["quantity"] = 2
	created := world.Do(http.MethodPost, "/v1/me/listings", body)
	id := created.Body["id"].(string)
	world.SetListingStatus(id, "published")

	listingID := uuid.MustParse(id)
	var wait sync.WaitGroup
	results := make(chan error, 3)
	for range 3 {
		wait.Add(1)
		go func() { defer wait.Done(); results <- world.Listings.ReserveInventory(t.Context(), listingID, 1) }()
	}
	wait.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		} else if !errors.Is(err, listing.ErrInventoryUnavailable) {
			t.Errorf("reserve: %v", err)
		}
	}
	if succeeded != 2 {
		t.Fatalf("successful reservations = %d, want exactly 2", succeeded)
	}
}

func uploadFiveImages(t *testing.T, world *testdata.World) []string {
	t.Helper()
	// DetectContentType identifies the JPEG signature; decoding pixels belongs to
	// browser compression, while the API verifies the declared bytes are an image.
	image := append([]byte{0xff, 0xd8, 0xff, 0xe0}, make([]byte, 600)...)
	ids := make([]string, 0, 5)
	for index := range 5 {
		uploaded := world.UploadImage(string(rune('a'+index))+".jpg", image)
		if uploaded.Status != http.StatusCreated {
			t.Fatalf("upload returned %d: %v", uploaded.Status, uploaded.Body)
		}
		ids = append(ids, uploaded.Body["id"].(string))
	}
	return ids
}

func validListingBody(categoryID string, mediaIDs []string) map[string]any {
	return map[string]any{
		"category_id": categoryID, "kind": "single", "inventory_mode": "tracked", "quantity": 12,
		"title": "Silk formal suit", "description": "A detailed description of this beautiful formal outfit.",
		"flaws": "None noticed", "condition": "like_new", "price_pkr": 12500, "city": "lahore",
		"media_ids": mediaIDs, "attributes": map[string]any{"construction": "stitched", "material": "silk", "color": "emerald"},
	}
}
