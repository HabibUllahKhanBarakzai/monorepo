package journey

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestHandleIsClaimedOnceAndOnlyOnce(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	world.Clock.Advance(2 * time.Minute)
	world.SignsUp("03002222222", "")
	taken := world.Do(http.MethodPatch, "/v1/me", map[string]any{"handle": "sana", "locale": "en"})

	if taken.Status != http.StatusUnprocessableEntity {
		t.Fatalf("claiming a taken handle returned %d, want 422", taken.Status)
	}
	if code := taken.Problems()[0]["code"]; code != "taken" {
		t.Errorf("reported %v, want taken", code)
	}
}

// Case is not part of a handle's identity. If `Sana` and `sana` were two
// accounts, a buyer could not tell one from the other — which is impersonation
// with no effort required.
func TestHandlesCollideAcrossCase(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	world.Clock.Advance(2 * time.Minute)
	world.SignsUp("03002222222", "")
	collision := world.Do(http.MethodPatch, "/v1/me", map[string]any{"handle": "SANA", "locale": "en"})

	if collision.Status != http.StatusUnprocessableEntity {
		t.Fatalf("claiming SANA after sana returned %d, want 422", collision.Status)
	}
}

func TestReservedHandlesCannotBeClaimed(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "")

	for _, handle := range []string{"admin", "preloved", "support", "official"} {
		t.Run(handle, func(t *testing.T) {
			result := world.Do(http.MethodPatch, "/v1/me", map[string]any{"handle": handle, "locale": "en"})

			if result.Status != http.StatusUnprocessableEntity {
				t.Fatalf("claiming %q returned %d, want 422", handle, result.Status)
			}
			if code := result.Problems()[0]["code"]; code != "reserved" {
				t.Errorf("reported %v, want reserved", code)
			}
		})
	}
}

func TestInvalidHandlesAreRefusedWithTheReasonAndTheLocale(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "")

	both := world.Do(http.MethodPatch, "/v1/me", map[string]any{"handle": "ab", "locale": "fr"})

	if both.Status != http.StatusUnprocessableEntity {
		t.Fatalf("returned %d, want 422", both.Status)
	}
	// Both problems at once: fixing the handle only to be told about the locale
	// is a second round trip on a connection that drops.
	fields := both.ProblemFields()
	if !slices.Contains(fields, "handle") || !slices.Contains(fields, "locale") {
		t.Errorf("problems on %v, want both handle and locale", fields)
	}
}

func TestAvailabilityAnswersWithSuggestionsWhenTaken(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	taken := world.Do(http.MethodGet, "/v1/handles/sana/availability", nil)
	free := world.Do(http.MethodGet, "/v1/handles/zohra.k/availability", nil)

	if taken.Body["available"] != false {
		t.Error("a claimed handle reported as available")
	}
	if reason := taken.Body["reason"]; reason != "taken" {
		t.Errorf("reason = %v, want taken", reason)
	}
	suggestions, _ := taken.Body["suggestions"].([]any)
	if len(suggestions) == 0 {
		t.Error("no suggestions offered for a taken handle")
	}
	for _, suggestion := range suggestions {
		if suggestion == "sana" {
			t.Error("suggested the handle that is taken")
		}
	}

	if free.Body["available"] != true {
		t.Errorf("an unclaimed handle reported unavailable: %v", free.Body)
	}
}

// A malformed handle gets the reason and no suggestions: offering "sana-k1" to
// someone who typed a dash is noise, because the shape is the problem.
func TestAvailabilityExplainsShapeWithoutSuggesting(t *testing.T) {
	world := testdata.NewWorld(t)

	result := world.Do(http.MethodGet, "/v1/handles/ab/availability", nil)

	if result.Body["available"] != false {
		t.Error("a too-short handle reported as available")
	}
	if reason := result.Body["reason"]; reason != "too_short" {
		t.Errorf("reason = %v, want too_short", reason)
	}
	if suggestions, _ := result.Body["suggestions"].([]any); len(suggestions) != 0 {
		t.Errorf("offered %v suggestions for a malformed handle, want none", suggestions)
	}
}

func TestSessionSurvivesAcrossRequests(t *testing.T) {
	world := testdata.NewWorld(t)
	created := world.SignsUp("03001111111", "sana")

	self := world.Do(http.MethodGet, "/v1/me", nil)

	if self.Status != http.StatusOK {
		t.Fatalf("GET /v1/me returned %d, want 200", self.Status)
	}
	if self.Body["id"] != created.Body["id"] {
		t.Errorf("returned account %v, want %v", self.Body["id"], created.Body["id"])
	}
}

func TestSignOutRevokesTheSession(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	if out := world.Do(http.MethodDelete, "/v1/auth/session", nil); out.Status != http.StatusNoContent {
		t.Fatalf("sign out returned %d, want 204", out.Status)
	}
	after := world.Do(http.MethodGet, "/v1/me", nil)

	if after.Status != http.StatusUnauthorized {
		t.Errorf("GET /v1/me after sign out returned %d, want 401", after.Status)
	}
}

// Session lifetime is a clock-driven rule like escrow and the dispute window, so
// it is testable without waiting thirty days.
func TestAnExpiredSessionIsRefused(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001111111", "sana")

	world.Clock.Advance(31 * 24 * time.Hour)

	after := world.Do(http.MethodGet, "/v1/me", nil)

	if after.Status != http.StatusUnauthorized {
		t.Errorf("GET /v1/me on an expired session returned %d, want 401", after.Status)
	}
}

func TestAnonymousCallersCannotReachTheAccount(t *testing.T) {
	world := testdata.NewWorld(t)

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/v1/me"},
		{http.MethodPatch, "/v1/me"},
		{http.MethodPost, "/v1/me/seller"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			result := world.DoAnonymously(route.method, route.path, map[string]any{})

			if result.Status != http.StatusUnauthorized {
				t.Errorf("returned %d, want 401", result.Status)
			}
		})
	}
}

// Guest browsing is allowed and the SEO surface depends on it, so the reference
// endpoints must not sit behind auth.
func TestReferenceDataIsPublic(t *testing.T) {
	world := testdata.NewWorld(t)

	cities := world.DoAnonymously(http.MethodGet, "/v1/cities", nil)

	if cities.Status != http.StatusOK {
		t.Fatalf("GET /v1/cities returned %d, want 200", cities.Status)
	}
	list, _ := cities.Body["cities"].([]any)
	if len(list) == 0 {
		t.Fatal("no cities returned")
	}
	// Acquisition targets Lahore and Karachi, so they lead the list and a client
	// needs no sorting logic to put the common answer first.
	first := list[0].(map[string]any)
	if first["code"] != "lahore" {
		t.Errorf("first city is %v, want lahore", first["code"])
	}
}
