package account

import (
	"slices"
	"testing"
)

func fieldsOf(problems []Problem) []string {
	fields := make([]string, 0, len(problems))
	for _, p := range problems {
		fields = append(fields, p.Field)
	}
	return fields
}

func validSoloRegistration() SellerRegistration {
	return SellerRegistration{
		Kind:  Solo,
		City:  "lahore",
		Terms: SellerTerms{ReplicaPolicy: true, ConditionDisclosure: true, OnPlatformDealing: true},
	}
}

func validBoutiqueRegistration() SellerRegistration {
	registration := validSoloRegistration()
	registration.Kind = Boutique
	registration.Storefront = &StorefrontDraft{Name: "Zohra Couture", Slug: "zohra-couture"}
	registration.FbrStatus = string(Filer)
	return registration
}

func TestInspectRegistrationAcceptsAValidSoloSeller(t *testing.T) {
	if problems := inspectRegistration(validSoloRegistration()); len(problems) > 0 {
		t.Fatalf("valid solo registration rejected: %v", fieldsOf(problems))
	}
}

func TestInspectRegistrationAcceptsAValidBoutique(t *testing.T) {
	if problems := inspectRegistration(validBoutiqueRegistration()); len(problems) > 0 {
		t.Fatalf("valid boutique registration rejected: %v", fieldsOf(problems))
	}
}

// The point of collecting problems: a seller on a 3G connection who ticked
// nothing should see every missing thing on one screen. Returning the first one
// turns one screen into four round trips, and that is where they leave.
func TestInspectRegistrationReturnsEveryProblemAtOnce(t *testing.T) {
	problems := inspectRegistration(SellerRegistration{Kind: Solo, City: ""})

	fields := fieldsOf(problems)
	for _, want := range []string{
		"city",
		"terms.replica_policy",
		"terms.condition_disclosure",
		"terms.on_platform_dealing",
	} {
		if !slices.Contains(fields, want) {
			t.Errorf("missing a problem for %q; got %v", want, fields)
		}
	}
}

// Each acceptance carries a different consequence — a permanent ban, a listing
// rejection, a lost escrow — so each must be refusable on its own.
func TestInspectRegistrationTreatsTheThreeTermsSeparately(t *testing.T) {
	cases := map[string]struct {
		terms SellerTerms
		field string
	}{
		"replica policy alone missing": {
			SellerTerms{ConditionDisclosure: true, OnPlatformDealing: true}, "terms.replica_policy",
		},
		"condition disclosure alone missing": {
			SellerTerms{ReplicaPolicy: true, OnPlatformDealing: true}, "terms.condition_disclosure",
		},
		"on-platform dealing alone missing": {
			SellerTerms{ReplicaPolicy: true, ConditionDisclosure: true}, "terms.on_platform_dealing",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			registration := validSoloRegistration()
			registration.Terms = tc.terms

			problems := inspectRegistration(registration)

			if len(problems) != 1 {
				t.Fatalf("got %d problems %v, want exactly 1", len(problems), fieldsOf(problems))
			}
			if problems[0].Field != tc.field {
				t.Errorf("problem on %q, want %q", problems[0].Field, tc.field)
			}
		})
	}
}

// Signup is national from launch: acquisition targets Lahore and Karachi, but an
// Abbottabad seller is told what delivery looks like rather than turned away.
func TestInspectRegistrationAllowsCitiesOutsideTheAcquisitionTargets(t *testing.T) {
	for _, city := range []string{"abbottabad", "quetta", "gilgit"} {
		registration := validSoloRegistration()
		registration.City = city

		if problems := inspectRegistration(registration); len(problems) > 0 {
			t.Errorf("city %q rejected: %v", city, fieldsOf(problems))
		}
	}
}

func TestInspectRegistrationRejectsAnUnknownCity(t *testing.T) {
	registration := validSoloRegistration()
	registration.City = "atlantis"

	problems := inspectRegistration(registration)

	if !slices.Contains(fieldsOf(problems), "city") {
		t.Errorf("unknown city accepted; got %v", fieldsOf(problems))
	}
}

func TestInspectRegistrationRequiresAStorefrontForABoutique(t *testing.T) {
	registration := validBoutiqueRegistration()
	registration.Storefront = nil

	problems := inspectRegistration(registration)

	if !slices.Contains(fieldsOf(problems), "storefront") {
		t.Errorf("boutique without a storefront accepted; got %v", fieldsOf(problems))
	}
}

// A solo seller carrying storefront fields is a client bug. Absorbing it would
// produce an account the buyer-facing code cannot classify.
func TestInspectRegistrationRejectsAStorefrontOnASoloSeller(t *testing.T) {
	registration := validSoloRegistration()
	registration.Storefront = &StorefrontDraft{Name: "Zohra Couture", Slug: "zohra-couture"}

	problems := inspectRegistration(registration)

	if !slices.Contains(fieldsOf(problems), "storefront") {
		t.Errorf("solo seller with a storefront accepted; got %v", fieldsOf(problems))
	}
}

func TestInspectRegistrationChecksStorefrontShape(t *testing.T) {
	cases := map[string]struct {
		mutate func(*StorefrontDraft)
		field  string
	}{
		"empty name":    {func(s *StorefrontDraft) { s.Name = "" }, "storefront.name"},
		"long name":     {func(s *StorefrontDraft) { s.Name = string(make([]byte, 61)) }, "storefront.name"},
		"dotted slug":   {func(s *StorefrontDraft) { s.Slug = "zohra.couture" }, "storefront.slug"},
		"short slug":    {func(s *StorefrontDraft) { s.Slug = "zo" }, "storefront.slug"},
		"dangling dash": {func(s *StorefrontDraft) { s.Slug = "zohra-" }, "storefront.slug"},
		"long bio": {func(s *StorefrontDraft) {
			s.Bio = string(make([]rune, 281))
		}, "storefront.bio"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			registration := validBoutiqueRegistration()
			storefront := *registration.Storefront
			tc.mutate(&storefront)
			registration.Storefront = &storefront

			problems := inspectRegistration(registration)

			if !slices.Contains(fieldsOf(problems), tc.field) {
				t.Errorf("expected a problem on %q; got %v", tc.field, fieldsOf(problems))
			}
		})
	}
}

// FBR status is captured but not yet acted on, so an absent value is valid and a
// nonsense value is not.
func TestInspectRegistrationTreatsFbrStatusAsOptionalButTyped(t *testing.T) {
	registration := validBoutiqueRegistration()
	registration.FbrStatus = ""
	if problems := inspectRegistration(registration); len(problems) > 0 {
		t.Errorf("absent FBR status rejected: %v", fieldsOf(problems))
	}

	registration.FbrStatus = "maybe"
	if !slices.Contains(fieldsOf(inspectRegistration(registration)), "fbr_status") {
		t.Error("unknown FBR status accepted")
	}
}
