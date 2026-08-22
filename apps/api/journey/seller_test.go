package journey

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestBuyerBecomesASoloSellerWithoutAnewAccount(t *testing.T) {
	world := testdata.NewWorld(t)
	buyer := world.SignsUp("03001111111", "sana")

	started := world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	if started.Status != http.StatusCreated {
		t.Fatalf("start selling returned %d: %v", started.Status, started.Body)
	}
	// Same account, now with a capability. Signup is never forked at Stage 1,
	// because a buyer who decides to sell months later is the common case.
	if started.Body["id"] != buyer.Body["id"] {
		t.Errorf("selling created account %v, want the existing %v", started.Body["id"], buyer.Body["id"])
	}

	seller := started.Body["seller"].(map[string]any)
	if seller["kind"] != "solo" {
		t.Errorf("kind = %v, want solo", seller["kind"])
	}
	if seller["trust_tier"] != "new" {
		t.Errorf("trust_tier = %v, want new", seller["trust_tier"])
	}
	if seller["storefront"] != nil {
		t.Errorf("storefront = %v on a solo seller, want null", seller["storefront"])
	}
}

// Seller policy defaults to a conservative COD ceiling. Buyer eligibility is a
// separate capability and still unlocks only after a completed prepaid order.
func TestANewSellerHasConservativeCODPolicyAndCannotBePaidOut(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	started := world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	seller := started.Body["seller"].(map[string]any)
	if seller["cod_enabled"] != true {
		t.Error("COD is disabled on a brand new seller")
	}
	if ceiling, _ := seller["cod_ceiling_paisa"].(float64); ceiling != 10_000_000 {
		t.Errorf("cod_ceiling_paisa = %v, want 10000000", ceiling)
	}

	verification := started.Body["verification"].(map[string]any)
	cnic := verification["cnic"].(map[string]any)
	// CNIC is required before the first payout, not before the first listing.
	// Asking a woman for her CNIC before she has sold anything is a large,
	// avoidable drop-off.
	if cnic["state"] != "not_submitted" {
		t.Errorf("cnic state = %v, want not_submitted", cnic["state"])
	}
	if verification["payout_destination_set"] != false {
		t.Error("a seller who has sold nothing claims a payout destination")
	}
	if verification["cod_eligible"] != false {
		t.Error("a buyer with no completed prepaid order is COD eligible")
	}
}

// The three acceptances are separate because each carries a different
// consequence, and a seller who ticked none should see all three at once.
func TestEveryUnacceptedTermIsReportedAtOnce(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	registration := testdata.SoloRegistration()
	registration["city"] = ""
	registration["terms"] = map[string]any{
		"replica_policy":       false,
		"condition_disclosure": false,
		"on_platform_dealing":  false,
	}

	refused := world.Do(http.MethodPost, "/v1/me/seller", registration)

	if refused.Status != http.StatusUnprocessableEntity {
		t.Fatalf("returned %d, want 422", refused.Status)
	}
	fields := refused.ProblemFields()
	for _, want := range []string{
		"city",
		"terms.replica_policy",
		"terms.condition_disclosure",
		"terms.on_platform_dealing",
	} {
		if !slices.Contains(fields, want) {
			t.Errorf("no problem reported for %q; got %v", want, fields)
		}
	}
}

func TestASingleUnacceptedTermBlocksSelling(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	registration := testdata.SoloRegistration()
	registration["terms"] = map[string]any{
		"replica_policy":       true,
		"condition_disclosure": true,
		"on_platform_dealing":  false,
	}

	refused := world.Do(http.MethodPost, "/v1/me/seller", registration)

	if refused.Status != http.StatusUnprocessableEntity {
		t.Fatalf("returned %d, want 422", refused.Status)
	}
	if fields := refused.ProblemFields(); !slices.Contains(fields, "terms.on_platform_dealing") {
		t.Errorf("problems on %v, want terms.on_platform_dealing", fields)
	}
	if self := world.Do(http.MethodGet, "/v1/me", nil); self.Body["seller"] != nil {
		t.Error("a seller row was created despite a refused term")
	}
}

func TestBoutiqueGetsAStorefrontThatPublishesImmediately(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "zohra")

	started := world.Do(http.MethodPost, "/v1/me/seller", testdata.BoutiqueRegistration("Zohra Couture", "zohra-couture"))

	if started.Status != http.StatusCreated {
		t.Fatalf("start selling returned %d: %v", started.Status, started.Body)
	}
	seller := started.Body["seller"].(map[string]any)
	if seller["kind"] != "boutique" {
		t.Errorf("kind = %v, want boutique", seller["kind"])
	}
	if seller["fbr_status"] != "filer" {
		t.Errorf("fbr_status = %v, want filer", seller["fbr_status"])
	}

	storefront, ok := seller["storefront"].(map[string]any)
	if !ok {
		t.Fatalf("storefront = %v, want an object", seller["storefront"])
	}
	if storefront["name"] != "Zohra Couture" || storefront["slug"] != "zohra-couture" {
		t.Errorf("storefront = %v, want the submitted name and slug", storefront)
	}
}

func TestABoutiqueNeedsAStorefront(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "zohra")

	registration := testdata.SoloRegistration()
	registration["kind"] = "boutique"

	refused := world.Do(http.MethodPost, "/v1/me/seller", registration)

	if refused.Status != http.StatusUnprocessableEntity {
		t.Fatalf("returned %d, want 422", refused.Status)
	}
	if fields := refused.ProblemFields(); !slices.Contains(fields, "storefront") {
		t.Errorf("problems on %v, want storefront", fields)
	}
}

// The slug is an SEO surface and appears in a permanent URL, so two boutiques
// cannot hold one.
func TestStorefrontSlugsAreUnique(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "zohra")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.BoutiqueRegistration("Zohra Couture", "zohra-couture"))

	world.Clock.Advance(2 * time.Minute)
	world.SignsUp("03002222222", "imitator")
	clash := world.Do(http.MethodPost, "/v1/me/seller", testdata.BoutiqueRegistration("Zohra Couture Copy", "zohra-couture"))

	if clash.Status != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate slug returned %d, want 422", clash.Status)
	}
	if fields := clash.ProblemFields(); !slices.Contains(fields, "storefront.slug") {
		t.Errorf("problems on %v, want storefront.slug", fields)
	}
}

func TestSlugAvailabilityReflectsClaimedStorefronts(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "zohra")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.BoutiqueRegistration("Zohra Couture", "zohra-couture"))

	taken := world.Do(http.MethodGet, "/v1/storefronts/zohra-couture/availability", nil)
	free := world.Do(http.MethodGet, "/v1/storefronts/lawn-room/availability", nil)

	if taken.Body["available"] != false {
		t.Error("a claimed slug reported as available")
	}
	if suggestions, _ := taken.Body["suggestions"].([]any); len(suggestions) == 0 {
		t.Error("no alternatives offered for a claimed slug")
	}
	if free.Body["available"] != true {
		t.Errorf("an unclaimed slug reported unavailable: %v", free.Body)
	}
}

// A solo seller carrying storefront fields is a client bug. Absorbed silently,
// it produces an account the buyer-facing code cannot classify.
func TestASoloSellerCannotSmuggleInAStorefront(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	registration := testdata.SoloRegistration()
	registration["storefront"] = map[string]any{"name": "Sneaky Shop", "slug": "sneaky-shop"}

	refused := world.Do(http.MethodPost, "/v1/me/seller", registration)

	if refused.Status != http.StatusUnprocessableEntity {
		t.Fatalf("returned %d, want 422", refused.Status)
	}
}

func TestSellingTwiceIsRefused(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	again := world.Do(http.MethodPost, "/v1/me/seller", testdata.BoutiqueRegistration("Sana Studio", "sana-studio"))

	if again.Status != http.StatusConflict {
		t.Errorf("second registration returned %d, want 409", again.Status)
	}
}

// Buyers see a handle, so there must be one before there is anything to sell.
func TestSellingRequiresAHandle(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "")

	refused := world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	if refused.Status != http.StatusConflict {
		t.Errorf("returned %d, want 409", refused.Status)
	}
}

// Signup is national from launch. An unserviceable city sets expectations rather
// than blocking the seller.
func TestSellersOutsideTheAcquisitionCitiesAreAccepted(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	registration := testdata.SoloRegistration()
	registration["city"] = "gilgit"

	started := world.Do(http.MethodPost, "/v1/me/seller", registration)

	if started.Status != http.StatusCreated {
		t.Fatalf("a Gilgit seller returned %d: %v", started.Status, started.Body)
	}
}

// Payout destination and CNIC have their own step, after the first sale. If this
// endpoint accepted them, the drop-off they were moved to avoid comes back.
func TestStartSellingRefusesPayoutAndIdentityFields(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	for field, value := range map[string]any{
		"cnic":            "35202-1234567-1",
		"iban":            "PK36SCBL0000001123456702",
		"legal_name":      "Sana Khan",
		"cod_enabled":     true,
		"trust_tier":      "trusted",
		"payout_provider": "jazzcash",
	} {
		t.Run(field, func(t *testing.T) {
			registration := testdata.SoloRegistration()
			registration[field] = value

			refused := world.Do(http.MethodPost, "/v1/me/seller", registration)

			if refused.Status != http.StatusUnprocessableEntity {
				t.Errorf("%q was accepted (%d), want a 422 rejecting the unknown field", field, refused.Status)
			}
		})
	}
}
