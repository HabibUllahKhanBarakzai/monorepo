package account

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

// AvailabilityResult answers "can I have this name", with the alternatives
// already worked out. Making the client invent suggestions guarantees three
// surfaces invent three different sets.
type AvailabilityResult struct {
	Value       string
	Available   bool
	Reason      Unavailable
	Suggestions []string
}

// CheckHandle reports whether a handle can be claimed.
//
// Advisory only. The unique index decides the actual winner, because anything
// checked before an insert is stale by the time the insert runs.
func (s *Service) CheckHandle(ctx context.Context, raw string) (AvailabilityResult, error) {
	handle := NormaliseHandle(raw)
	result := AvailabilityResult{Value: handle, Suggestions: []string{}}

	if reason := InspectHandle(handle); reason != Available {
		result.Reason = reason
		// No suggestions for a malformed handle: the shape is the problem, and
		// offering "shad.i1" to someone who typed a space is noise.
		return result, nil
	}

	reason, err := s.handleStatus(ctx, handle)
	if err != nil {
		return AvailabilityResult{}, err
	}
	if reason == Available {
		result.Available = true
		return result, nil
	}

	result.Reason = reason
	result.Suggestions = suggestHandles(handle, func(candidate string) bool {
		status, err := s.handleStatus(ctx, candidate)
		return err == nil && status == Available
	}, 3)
	return result, nil
}

func (s *Service) handleStatus(ctx context.Context, handle string) (Unavailable, error) {
	reserved, err := s.db.Read().HandleIsReserved(ctx, handle)
	if err != nil {
		return "", fmt.Errorf("check reserved handle: %w", err)
	}
	if reserved {
		return Reserved, nil
	}
	claimed, err := s.db.Read().HandleIsClaimed(ctx, &handle)
	if err != nil {
		return "", fmt.Errorf("check claimed handle: %w", err)
	}
	if claimed {
		return Taken, nil
	}
	return Available, nil
}

// CheckSlug reports whether a storefront slug can be claimed.
func (s *Service) CheckSlug(ctx context.Context, raw string) (AvailabilityResult, error) {
	slug := NormaliseHandle(raw)
	result := AvailabilityResult{Value: slug, Suggestions: []string{}}

	if reason := InspectSlug(slug); reason != Available {
		result.Reason = reason
		return result, nil
	}

	claimed, err := s.db.Read().StorefrontSlugIsClaimed(ctx, &slug)
	if err != nil {
		return AvailabilityResult{}, fmt.Errorf("check claimed slug: %w", err)
	}
	if claimed {
		result.Reason = Taken
		result.Suggestions = s.suggestSlugs(ctx, slug)
		return result, nil
	}
	result.Available = true
	return result, nil
}

func (s *Service) suggestSlugs(ctx context.Context, base string) []string {
	candidates := []string{base + "-pk", base + "-official", base + "-store", base + "-2"}
	suggestions := make([]string, 0, 3)
	for _, candidate := range candidates {
		if len(suggestions) == 3 || InspectSlug(candidate) != Available {
			continue
		}
		claimed, err := s.db.Read().StorefrontSlugIsClaimed(ctx, &candidate)
		if err != nil || claimed {
			continue
		}
		suggestions = append(suggestions, candidate)
	}
	return suggestions
}

type ProfileCompletion struct {
	Handle string
	Locale string
}

// CompleteProfile sets the handle and locale, finishing Stage 1.
//
// Nothing else is collected: not legal name, email, address, CNIC, payout
// destination, gender or date of birth. Each has a later step where it is
// actually needed, and every extra field here costs conversion on a connection
// that drops.
func (s *Service) CompleteProfile(ctx context.Context, userID uuid.UUID, completion ProfileCompletion) (Account, error) {
	handle := NormaliseHandle(completion.Handle)
	locale := Locale(completion.Locale)

	var problems []Problem
	if reason := InspectHandle(handle); reason != Available {
		problems = append(problems, Problem{Field: "handle", Code: string(reason), Message: reason.Message("That handle")})
	}
	if !locale.Supported() {
		problems = append(problems, Problem{Field: "locale", Code: "locale_unsupported", Message: "Choose English or Urdu."})
	}
	if len(problems) > 0 {
		return Account{}, invalid(problems...)
	}

	reserved, err := s.db.Read().HandleIsReserved(ctx, handle)
	if err != nil {
		return Account{}, fmt.Errorf("check reserved handle: %w", err)
	}
	if reserved {
		return Account{}, invalid(Problem{Field: "handle", Code: string(Reserved), Message: Reserved.Message("That handle")})
	}

	err = s.db.Write(ctx, func(q *store.Queries) error {
		_, err := q.ClaimHandle(ctx, store.ClaimHandleParams{
			ID:     userID,
			Handle: &handle,
			Locale: string(locale),
		})
		return err
	})
	switch {
	// The index, not a prior lookup, is what resolves two people claiming one
	// handle in the same second.
	case pg.IsUniqueViolation(err, ""):
		return Account{}, invalid(Problem{Field: "handle", Code: string(Taken), Message: Taken.Message("That handle")})
	case pg.IsNotFound(err):
		return Account{}, ErrNoSession
	case err != nil:
		return Account{}, fmt.Errorf("claim handle: %w", err)
	}

	return s.FetchAccount(ctx, userID)
}
