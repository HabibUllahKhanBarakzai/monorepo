package account

import (
	"slices"
	"testing"
)

func TestInspectHandleAcceptsWhatBuyersWillSee(t *testing.T) {
	for _, handle := range []string{"sana", "sana.k", "sana_k", "lawn.lover.99", "a1b"} {
		if reason := InspectHandle(handle); reason != Available {
			t.Errorf("InspectHandle(%q) = %q, want available", handle, reason)
		}
	}
}

func TestInspectHandleRejectsShapesThatEnableImpersonation(t *testing.T) {
	cases := map[string]struct {
		handle string
		reason Unavailable
	}{
		"too short":            {"ab", TooShort},
		"too long":             {"abcdefghijabcdefghijabcdefghijx", TooLong},
		"uppercase":            {"Sana", InvalidCharacters},
		"space":                {"sana k", InvalidCharacters},
		"dash":                 {"sana-k", InvalidCharacters},
		"urdu script":          {"ثنا", InvalidCharacters},
		"leading dot":          {".sana", BadEdges},
		"trailing underscore":  {"sana_", BadEdges},
		"consecutive dots":     {"sana..k", RepeatedSeparators},
		"mixed separator pair": {"sana._k", RepeatedSeparators},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if reason := InspectHandle(tc.handle); reason != tc.reason {
				t.Errorf("InspectHandle(%q) = %q, want %q", tc.handle, reason, tc.reason)
			}
		})
	}
}

// Case is not part of a handle's identity. If it were, `Sana` and `sana` would
// be two accounts a buyer cannot tell apart, which is the whole impersonation
// problem in one line.
func TestNormaliseHandleCollapsesCase(t *testing.T) {
	if got := NormaliseHandle("  SaNa.K  "); got != "sana.k" {
		t.Errorf("NormaliseHandle = %q, want %q", got, "sana.k")
	}
}

func TestSlugFromNameProducesAUrlSafeDefault(t *testing.T) {
	cases := map[string]string{
		"Zohra Couture":       "zohra-couture",
		"  Zohra   Couture  ": "zohra-couture",
		"Zohra & Co.":         "zohra-co",
		"Zohra-Couture":       "zohra-couture",
		"Zohra_Couture":       "zohra-couture",
		"THE Lawn Room":       "the-lawn-room",
		"Studio 47":           "studio-47",
		"---Zohra---":         "zohra",
		"زہرہ کوتور":          "",
		"Zohra زہرہ Couture":  "zohra-couture",
		"Zohra!!! Couture???": "zohra-couture",
		"a very very very very very long boutique name that overflows": "a-very-very-very-very-very-long-boutique",
	}

	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			if got := SlugFromName(name); got != want {
				t.Errorf("SlugFromName(%q) = %q, want %q", name, got, want)
			}
		})
	}
}

// A slug lands in a permanent URL, so anything the derivation emits must already
// be a slug the validator accepts. Otherwise the default value fails its own
// form on submit.
func TestSlugFromNameEmitsOnlyValidSlugs(t *testing.T) {
	for _, name := range []string{"Zohra Couture", "Studio 47", "THE Lawn Room", "Zohra & Co."} {
		slug := SlugFromName(name)
		if reason := InspectSlug(slug); reason != Available {
			t.Errorf("SlugFromName(%q) = %q, which InspectSlug rejects as %q", name, slug, reason)
		}
	}
}

func TestInspectSlugRejectsDotsAndBadEdges(t *testing.T) {
	cases := map[string]Unavailable{
		"zohra.couture": InvalidCharacters, // a dot in a path reads as a file extension
		"zohra_couture": InvalidCharacters,
		"-zohra":        BadEdges,
		"zohra-":        BadEdges,
		"zohra--co":     RepeatedSeparators,
		"zo":            TooShort,
	}

	for slug, want := range cases {
		t.Run(slug, func(t *testing.T) {
			if got := InspectSlug(slug); got != want {
				t.Errorf("InspectSlug(%q) = %q, want %q", slug, got, want)
			}
		})
	}
}

func TestSuggestHandlesOffersValidUntakenAlternatives(t *testing.T) {
	taken := map[string]bool{"sana": true, "sana.pk": true, "sana_pk": true}

	suggestions := suggestHandles("sana", func(candidate string) bool { return !taken[candidate] }, 3)

	if len(suggestions) != 3 {
		t.Fatalf("got %d suggestions, want 3", len(suggestions))
	}
	for _, suggestion := range suggestions {
		if taken[suggestion] {
			t.Errorf("suggested %q, which is taken", suggestion)
		}
		if reason := InspectHandle(suggestion); reason != Available {
			t.Errorf("suggested %q, which is itself invalid (%s)", suggestion, reason)
		}
	}
	if slices.Contains(suggestions, "sana") {
		t.Error("suggested the handle the user could not have")
	}
}

// A handle at the length limit must not produce suggestions past it — the
// suggestion is offered as a one-tap fix, so an invalid one is a dead end.
func TestSuggestHandlesRespectsTheLengthCeiling(t *testing.T) {
	atLimit := "abcdefghijabcdefghijabcdefghij" // exactly 30

	suggestions := suggestHandles(atLimit, func(string) bool { return true }, 3)

	for _, suggestion := range suggestions {
		if len(suggestion) > handleMaxLength {
			t.Errorf("suggested %q at %d characters, over the %d limit", suggestion, len(suggestion), handleMaxLength)
		}
	}
}
