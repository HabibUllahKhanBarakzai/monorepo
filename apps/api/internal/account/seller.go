package account

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

// SellerTerms is three acceptances, not one checkbox.
//
// Each carries a different consequence — a permanent ban, a listing rejection,
// a lost escrow — and one boolean cannot evidence which of them the seller
// actually read. They are stored as separate timestamps for the same reason.
type SellerTerms struct {
	ReplicaPolicy       bool
	ConditionDisclosure bool
	OnPlatformDealing   bool
}

type StorefrontDraft struct {
	Name      string
	Slug      string
	Bio       string
	LogoURL   string
	BannerURL string
}

type SellerRegistration struct {
	Kind       SellerKind
	City       string
	Terms      SellerTerms
	Storefront *StorefrontDraft
	FbrStatus  string
}

// StartSelling enables the seller capability on an existing account.
//
// Signup is never forked at Stage 1. Forking duplicates OTP handling and blocks
// the common case: a buyer who decides to sell months later.
//
// Payout details and CNIC are deliberately not collected here. CNIC is required
// before the first payout, not before the first listing, and asking a woman for
// her CNIC before she has sold anything is a large, avoidable drop-off.
func (s *Service) StartSelling(ctx context.Context, userID uuid.UUID, registration SellerRegistration) (Account, error) {
	account, err := s.FetchAccount(ctx, userID)
	if err != nil {
		return Account{}, err
	}
	if !account.ProfileComplete() {
		return Account{}, ErrProfileIncomplete
	}
	if account.Sells() {
		return Account{}, ErrAlreadySelling
	}

	problems := inspectRegistration(registration)
	if len(problems) > 0 {
		return Account{}, invalid(problems...)
	}

	params := store.InsertSellerParams{
		UserID:                  userID,
		Kind:                    string(registration.Kind),
		City:                    registration.City,
		ReplicaPolicyAcceptedAt: timestamp(s.clock.Now()),
		FbrStatus:               optional(registration.FbrStatus),
	}
	if registration.Kind == Boutique {
		slug := NormaliseHandle(registration.Storefront.Slug)
		name := strings.TrimSpace(registration.Storefront.Name)
		params.StorefrontName = &name
		params.StorefrontSlug = &slug
		params.StorefrontBio = optional(strings.TrimSpace(registration.Storefront.Bio))
		params.LogoUrl = optional(registration.Storefront.LogoURL)
		params.BannerUrl = optional(registration.Storefront.BannerURL)
	}

	err = s.db.Write(ctx, func(q *store.Queries) error {
		// COD stays off and the ceiling stays zero: COD unlocks after one
		// delivered prepaid order, and the trust tier then governs the ceiling.
		// Neither is a column this call is allowed to set.
		_, err := q.InsertSeller(ctx, params)
		return err
	})
	switch {
	case pg.IsUniqueViolation(err, "sellers_pkey"):
		return Account{}, ErrAlreadySelling
	case pg.IsUniqueViolation(err, "sellers_storefront_slug_key"):
		return Account{}, invalid(Problem{Field: "storefront.slug", Code: string(Taken), Message: "That storefront address was just taken."})
	case err != nil:
		return Account{}, fmt.Errorf("insert seller: %w", err)
	}

	return s.FetchAccount(ctx, userID)
}

// inspectRegistration collects every problem at once. A seller who left all
// three acceptances unticked and picked no city sees four messages on one
// screen, not four round trips.
func inspectRegistration(registration SellerRegistration) []Problem {
	var problems []Problem

	if !registration.Kind.Known() {
		problems = append(problems, Problem{Field: "kind", Code: "kind_unknown", Message: "Choose selling as an individual or as a boutique."})
	}

	// Drives courier serviceability and rate quoting. Not restricted to the
	// acquisition cities: national shipping exists from launch, so an
	// unserviceable city sets expectations rather than blocking signup.
	if _, found := geo.FindCity(registration.City); !found {
		problems = append(problems, Problem{Field: "city", Code: "city_unknown", Message: "Choose the city you will ship from."})
	}

	if !registration.Terms.ReplicaPolicy {
		problems = append(problems, Problem{
			Field: "terms.replica_policy", Code: "not_accepted",
			Message: "Accept the replica policy: labelled replicas are allowed, passing one off as genuine is a permanent ban.",
		})
	}
	if !registration.Terms.ConditionDisclosure {
		problems = append(problems, Problem{
			Field: "terms.condition_disclosure", Code: "not_accepted",
			Message: "Accept the condition rules: five photos, a tag shot, a flaw shot, and the flaw described in words.",
		})
	}
	if !registration.Terms.OnPlatformDealing {
		problems = append(problems, Problem{
			Field: "terms.on_platform_dealing", Code: "not_accepted",
			Message: "Accept that negotiation and payment stay on Preloved.",
		})
	}

	if registration.FbrStatus != "" && !FbrStatus(registration.FbrStatus).Known() {
		problems = append(problems, Problem{Field: "fbr_status", Code: "fbr_status_unknown", Message: "Choose filer, non-filer, or not sure."})
	}

	return append(problems, inspectStorefront(registration)...)
}

func inspectStorefront(registration SellerRegistration) []Problem {
	if registration.Kind == Solo {
		if registration.Storefront != nil {
			// A solo seller with a storefront is a client bug. Absorbing it here
			// produces an account the buyer-facing code cannot classify.
			return []Problem{{Field: "storefront", Code: "not_applicable", Message: "Storefront details apply to boutiques only."}}
		}
		return nil
	}
	if registration.Kind != Boutique {
		return nil
	}
	if registration.Storefront == nil {
		return []Problem{{Field: "storefront", Code: "storefront_required", Message: "A boutique needs a storefront name."}}
	}

	var problems []Problem
	name := strings.TrimSpace(registration.Storefront.Name)
	switch {
	case len(name) < 2:
		problems = append(problems, Problem{Field: "storefront.name", Code: "too_short", Message: "Enter your boutique's name."})
	case len(name) > 60:
		problems = append(problems, Problem{Field: "storefront.name", Code: "too_long", Message: "That name is too long."})
	}

	slug := NormaliseHandle(registration.Storefront.Slug)
	if reason := InspectSlug(slug); reason != Available {
		problems = append(problems, Problem{Field: "storefront.slug", Code: string(reason), Message: reason.Message("That storefront address")})
	}

	if len([]rune(registration.Storefront.Bio)) > 280 {
		problems = append(problems, Problem{Field: "storefront.bio", Code: "too_long", Message: "Keep the bio under 280 characters."})
	}
	return problems
}
