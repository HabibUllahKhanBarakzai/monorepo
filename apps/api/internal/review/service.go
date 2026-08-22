package review

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

type Service struct {
	db            *pg.DB
	clock         clock.Clock
	notifications *notification.Service
}

func NewService(db *pg.DB, currentClock clock.Clock, notifications *notification.Service) *Service {
	return &Service{db: db, clock: currentClock, notifications: notifications}
}

func (s *Service) Submit(ctx context.Context, buyerUserID, orderID uuid.UUID, input Draft) (Item, error) {
	input, err := normalizeDraft(input)
	if err != nil {
		return Item{}, err
	}
	var created store.OrderReview
	var notice notification.Item
	err = s.db.Write(ctx, func(q *store.Queries) error {
		orderRow, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if pg.IsNotFound(fetchErr) || orderRow.BuyerUserID != buyerUserID {
			return ErrNotFound
		}
		if fetchErr != nil {
			return fetchErr
		}
		if orderRow.Status != "completed" {
			return ErrNotEligible
		}
		created, fetchErr = q.InsertOrderReview(ctx, store.InsertOrderReviewParams{OrderID: orderID, ReviewerUserID: buyerUserID, SellerUserID: orderRow.SellerUserID, Rating: input.Rating, Comment: nullable(input.Comment), Anonymous: input.Anonymous})
		if pg.IsUniqueViolation(fetchErr, "order_reviews_order_id_key") {
			return ErrAlreadySubmitted
		}
		if fetchErr != nil {
			return fetchErr
		}
		notice, fetchErr = s.notifications.CreateWithin(ctx, q, notification.Draft{RecipientUserID: orderRow.SellerUserID, Kind: notification.KindReviewReceived,
			Title: "New verified review", Body: "A buyer reviewed a completed order. Open your public seller profile to see it.", ResourceKind: notification.ResourceOrder,
			ResourceID: orderID, Destination: "/sellers/" + sellerHandle(ctx, q, orderRow.SellerUserID), DedupeKey: "review:" + created.ID.String() + ":published"})
		return fetchErr
	})
	if err != nil {
		return Item{}, err
	}
	s.notifications.Publish(notice)
	return itemFrom(created), nil
}

func (s *Service) PublicSeller(ctx context.Context, handle string) (SellerProfile, error) {
	handle = strings.ToLower(strings.TrimSpace(handle))
	row, err := s.db.Read().FetchPublicSellerProfile(ctx, &handle)
	if pg.IsNotFound(err) {
		return SellerProfile{}, ErrNotFound
	}
	if err != nil {
		return SellerProfile{}, err
	}
	reputationRow, err := s.db.Read().FetchSellerReputation(ctx, row.UserID)
	if err != nil {
		return SellerProfile{}, err
	}
	reviewRows, err := s.db.Read().ListPublishedSellerReviews(ctx, row.UserID)
	if err != nil {
		return SellerProfile{}, err
	}
	profile := SellerProfile{UserID: row.UserID, Handle: value(row.Handle), JoinedAt: row.JoinedAt.Time, Kind: row.Kind, City: row.City,
		StorefrontName: value(row.StorefrontName), StorefrontBio: value(row.StorefrontBio), Reputation: reputationFrom(reputationRow), Reviews: make([]Item, 0, len(reviewRows))}
	for _, reviewRow := range reviewRows {
		profile.Reviews = append(profile.Reviews, Item{ID: reviewRow.ID, OrderID: reviewRow.OrderID, ReviewerUserID: reviewRow.ReviewerUserID,
			SellerUserID: reviewRow.SellerUserID, ReviewerHandle: reviewRow.ReviewerHandle, ItemTitle: reviewRow.ItemTitle, Rating: reviewRow.Rating,
			Comment: value(reviewRow.Comment), Anonymous: reviewRow.Anonymous, Status: reviewRow.Status, CreatedAt: reviewRow.CreatedAt.Time})
	}
	return profile, nil
}

func (s *Service) Reputation(ctx context.Context, sellerUserID uuid.UUID) (Reputation, error) {
	row, err := s.db.Read().FetchSellerReputation(ctx, sellerUserID)
	if err != nil {
		return Reputation{}, err
	}
	return reputationFrom(row), nil
}

func (s *Service) ListMaintenance(ctx context.Context, actor uuid.UUID, status string) ([]Item, error) {
	if err := requireAdmin(ctx, s.db.Read(), actor); err != nil {
		return nil, err
	}
	rows, err := s.db.Read().ListMaintenanceReviews(ctx, status)
	if err != nil {
		return nil, err
	}
	result := make([]Item, 0, len(rows))
	for _, row := range rows {
		result = append(result, Item{ID: row.ID, OrderID: row.OrderID, ReviewerUserID: row.ReviewerUserID, SellerUserID: row.SellerUserID,
			ReviewerHandle: value(row.ReviewerHandle), SellerHandle: value(row.SellerHandle), ItemTitle: row.ItemTitle, Rating: row.Rating,
			Comment: value(row.Comment), Anonymous: row.Anonymous, Status: row.Status, ModerationNote: value(row.ModerationNote), CreatedAt: row.CreatedAt.Time, ModeratedAt: optional(row.ModeratedAt)})
	}
	return result, nil
}

func (s *Service) Moderate(ctx context.Context, actor, reviewID uuid.UUID, input ModerationDecision) (Item, error) {
	input.Note = strings.Join(strings.Fields(input.Note), " ")
	if input.Action != "hide" && input.Action != "restore" {
		return Item{}, ErrActionNotAllowed
	}
	if len(input.Note) < 5 || len(input.Note) > 500 {
		return Item{}, invalid("note", "Record a moderation reason in 5 to 500 characters.")
	}
	status := "hidden"
	if input.Action == "restore" {
		status = "published"
	}
	var updated store.OrderReview
	err := s.db.Write(ctx, func(q *store.Queries) error {
		if err := requireAdmin(ctx, q, actor); err != nil {
			return err
		}
		if _, err := q.FetchReviewForUpdate(ctx, reviewID); pg.IsNotFound(err) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		var updateErr error
		updated, updateErr = q.ModerateReview(ctx, store.ModerateReviewParams{Status: status, ModerationNote: &input.Note, ModeratedBy: &actor, ModeratedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, ID: reviewID})
		if pg.IsNotFound(updateErr) {
			return ErrActionNotAllowed
		}
		return updateErr
	})
	if err != nil {
		return Item{}, err
	}
	return itemFrom(updated), nil
}

func normalizeDraft(input Draft) (Draft, error) {
	input.Comment = strings.Join(strings.Fields(input.Comment), " ")
	if input.Rating < 1 || input.Rating > 5 {
		return Draft{}, invalid("rating", "Choose a rating from 1 to 5 stars.")
	}
	if input.Comment != "" && (len([]rune(input.Comment)) < 10 || len([]rune(input.Comment)) > 1000) {
		return Draft{}, invalid("comment", "Write 10 to 1,000 characters, or leave the comment empty.")
	}
	return input, nil
}

func requireAdmin(ctx context.Context, q *store.Queries, actor uuid.UUID) error {
	allowed, err := q.UserIsAdmin(ctx, actor)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}
func reputationFrom(row store.FetchSellerReputationRow) Reputation {
	return Reputation{ItemsSold: row.ItemsSold, AverageRating: row.AverageRating, ReviewCount: row.ReviewCount, Histogram: map[int]int64{5: row.Rating5, 4: row.Rating4, 3: row.Rating3, 2: row.Rating2, 1: row.Rating1}}
}
func itemFrom(row store.OrderReview) Item {
	return Item{ID: row.ID, OrderID: row.OrderID, ReviewerUserID: row.ReviewerUserID, SellerUserID: row.SellerUserID, Rating: row.Rating, Comment: value(row.Comment), Anonymous: row.Anonymous, Status: row.Status, ModerationNote: value(row.ModerationNote), CreatedAt: row.CreatedAt.Time, ModeratedAt: optional(row.ModeratedAt)}
}
func sellerHandle(ctx context.Context, q *store.Queries, id uuid.UUID) string {
	account, err := q.FetchAccount(ctx, id)
	if err != nil {
		return "seller"
	}
	return value(account.User.Handle)
}
func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func value(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func optional(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}
func invalid(field, message string) error {
	return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: "invalid", Message: message}}}
}
