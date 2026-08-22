package moderation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

type ListingReader interface {
	FetchOwned(context.Context, uuid.UUID, uuid.UUID) (listing.Item, error)
}

type URLResolver interface {
	PublicURL(objectKey string) string
}

type Service struct {
	db       *pg.DB
	listings ListingReader
	resolver URLResolver
}

func NewService(db *pg.DB, listings ListingReader, resolver URLResolver) *Service {
	return &Service{db: db, listings: listings, resolver: resolver}
}

func (s *Service) ListPending(ctx context.Context, actorUserID uuid.UUID) ([]Summary, error) {
	if err := requireAdmin(ctx, s.db.Read(), actorUserID); err != nil {
		return nil, err
	}
	rows, err := s.db.Read().ListPendingModerationListings(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Summary, 0, len(rows))
	for _, row := range rows {
		var coverURL *string
		if row.CoverObjectKey != nil {
			url := s.resolver.PublicURL(*row.CoverObjectKey)
			coverURL = &url
		}
		submittedAt := row.UpdatedAt.Time
		if row.SubmittedAt.Valid {
			submittedAt = row.SubmittedAt.Time
		}
		items = append(items, Summary{
			ID: row.ID, Title: row.Title, CategoryNameEn: row.CategoryNameEn,
			PricePKR: row.PricePkr, SellerUserID: row.SellerUserID,
			SellerHandle: valueOrEmpty(row.SellerHandle), CoverURL: coverURL,
			SubmittedAt: submittedAt,
		})
	}
	return items, nil
}

func (s *Service) FetchPending(ctx context.Context, actorUserID, listingID uuid.UUID) (Review, error) {
	if err := requireAdmin(ctx, s.db.Read(), actorUserID); err != nil {
		return Review{}, err
	}
	contextRow, err := s.db.Read().FetchPendingModerationContext(ctx, listingID)
	if err != nil {
		if pg.IsNotFound(err) {
			return Review{}, ErrNotFound
		}
		return Review{}, err
	}
	item, err := s.listings.FetchOwned(ctx, contextRow.SellerUserID, listingID)
	if err != nil {
		return Review{}, err
	}
	return Review{
		Listing: item, SellerUserID: contextRow.SellerUserID,
		SellerHandle: valueOrEmpty(contextRow.SellerHandle), SubmittedAt: contextRow.SubmittedAt.Time,
	}, nil
}

func (s *Service) Decide(ctx context.Context, actorUserID, listingID uuid.UUID, input DecisionInput) (listing.Item, error) {
	if err := requireAdmin(ctx, s.db.Read(), actorUserID); err != nil {
		return listing.Item{}, err
	}
	decision, err := planDecision(input)
	if err != nil {
		return listing.Item{}, err
	}

	var sellerUserID uuid.UUID
	err = s.db.Write(ctx, func(q *store.Queries) error {
		if err := requireAdmin(ctx, q, actorUserID); err != nil {
			return err
		}
		owner, err := q.ModeratePendingListing(ctx, store.ModeratePendingListingParams{
			ID: listingID, ToStatus: string(decision.status), ModerationNote: decision.note,
		})
		if err != nil {
			if pg.IsNotFound(err) {
				return ErrAlreadyReviewed
			}
			return err
		}
		sellerUserID = owner
		from := string(listing.StatusPendingModeration)
		return q.InsertListingStatusEvent(ctx, store.InsertListingStatusEventParams{
			ListingID: listingID, ActorUserID: actorUserID, FromStatus: &from,
			ToStatus: string(decision.status), Reason: decision.note,
		})
	})
	if err != nil {
		return listing.Item{}, err
	}
	return s.listings.FetchOwned(ctx, sellerUserID, listingID)
}

type decisionPlan struct {
	status listing.Status
	note   *string
}

func planDecision(input DecisionInput) (decisionPlan, error) {
	note := strings.Join(strings.Fields(input.Note), " ")
	switch input.Decision {
	case DecisionApprove:
		return decisionPlan{status: listing.StatusPublished}, nil
	case DecisionReject:
		if len(note) < 10 || len(note) > 1000 {
			return decisionPlan{}, validation.Invalid{Problems: []validation.Problem{{
				Field: "note", Code: "length", Message: "Explain the required changes in 10 to 1,000 characters.",
			}}}
		}
		return decisionPlan{status: listing.StatusRejected, note: &note}, nil
	default:
		return decisionPlan{}, validation.Invalid{Problems: []validation.Problem{{
			Field: "decision", Code: "unknown", Message: "Choose approve or reject.",
		}}}
	}
}

func requireAdmin(ctx context.Context, q *store.Queries, actorUserID uuid.UUID) error {
	allowed, err := q.UserIsAdmin(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
