package negotiation

import (
	"context"
	"fmt"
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

func (s *Service) Start(ctx context.Context, buyerUserID uuid.UUID, input StartInput) (Thread, error) {
	if input.ListingID == uuid.Nil {
		return Thread{}, invalid("listing_id", "required", "Choose an item before making an offer.")
	}
	var created store.Negotiation
	var notice notification.Item
	err := s.db.Write(ctx, func(q *store.Queries) error {
		listing, err := q.FetchNegotiableListingForUpdate(ctx, input.ListingID)
		if pg.IsNotFound(err) {
			return ErrListingUnavailable
		}
		if err != nil {
			return err
		}
		if listing.SellerUserID == buyerUserID {
			return ErrOwnListing
		}
		if listing.ListingStatus != "published" || listing.QuantityAvailable < 1 {
			return ErrListingUnavailable
		}
		if err := validateAmount(input.AmountPKR, listing.PricePkr); err != nil {
			return err
		}
		created, err = q.InsertNegotiation(ctx, store.InsertNegotiationParams{
			ListingID: input.ListingID, VariantID: listing.VariantID,
			BuyerUserID: buyerUserID, SellerUserID: listing.SellerUserID,
			ListPricePkr: listing.PricePkr,
		})
		if pg.IsUniqueViolation(err, "negotiations_open_buyer_listing_idx") {
			return ErrAlreadyActive
		}
		if err != nil {
			return err
		}
		proposal, err := q.InsertNegotiationOffer(ctx, store.InsertNegotiationOfferParams{
			NegotiationID: created.ID, ProposedByUserID: buyerUserID, AmountPkr: input.AmountPKR,
			ExpiresAt: timestamp(s.clock.Now().Add(ProposalWindow)),
		})
		if err != nil {
			return err
		}
		notice, err = s.notifications.CreateWithin(ctx, q, notification.Draft{
			RecipientUserID: listing.SellerUserID, Kind: notification.KindOfferReceived,
			Title: "New offer received", Body: fmt.Sprintf("A buyer offered PKR %d for %s.", input.AmountPKR, listing.Title),
			ResourceKind: notification.ResourceNegotiation, ResourceID: created.ID,
			Destination: "/listings/offers/" + created.ID.String(),
			DedupeKey:   "offer:" + proposal.ID.String() + ":received",
		})
		return err
	})
	if err != nil {
		return Thread{}, err
	}
	s.notifications.Publish(notice)
	return s.FetchBuyer(ctx, buyerUserID, created.ID)
}

func (s *Service) ListBuyer(ctx context.Context, buyerUserID uuid.UUID) ([]Thread, error) {
	if err := s.expire(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.Read().ListNegotiationsForBuyer(ctx, buyerUserID)
	if err != nil {
		return nil, err
	}
	items := make([]Thread, 0, len(rows))
	for _, row := range rows {
		item, err := s.enrich(ctx, threadRecord{
			ID: row.ID, ListingID: row.ListingID, VariantID: row.VariantID,
			BuyerUserID: row.BuyerUserID, SellerUserID: row.SellerUserID,
			Title: row.Title, BuyerHandle: text(row.BuyerHandle), SellerHandle: text(row.SellerHandle),
			ListPricePKR: row.ListPricePkr, CurrentListPricePKR: row.CurrentListPricePkr,
			Status: row.Status, AcceptedOfferID: row.AcceptedOfferID, ListingAvailable: boolean(row.ListingAvailable),
			CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
		})
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) ListSeller(ctx context.Context, sellerUserID uuid.UUID) ([]Thread, error) {
	if err := s.expire(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.Read().ListNegotiationsForSeller(ctx, sellerUserID)
	if err != nil {
		return nil, err
	}
	items := make([]Thread, 0, len(rows))
	for _, row := range rows {
		item, err := s.enrich(ctx, threadRecord{
			ID: row.ID, ListingID: row.ListingID, VariantID: row.VariantID,
			BuyerUserID: row.BuyerUserID, SellerUserID: row.SellerUserID,
			Title: row.Title, BuyerHandle: text(row.BuyerHandle), SellerHandle: text(row.SellerHandle),
			ListPricePKR: row.ListPricePkr, CurrentListPricePKR: row.CurrentListPricePkr,
			Status: row.Status, AcceptedOfferID: row.AcceptedOfferID, ListingAvailable: boolean(row.ListingAvailable),
			CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
		})
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) FetchBuyer(ctx context.Context, buyerUserID, id uuid.UUID) (Thread, error) {
	if err := s.expire(ctx); err != nil {
		return Thread{}, err
	}
	row, err := s.db.Read().FetchNegotiationForBuyer(ctx, store.FetchNegotiationForBuyerParams{ID: id, BuyerUserID: buyerUserID})
	if pg.IsNotFound(err) {
		return Thread{}, ErrNotFound
	}
	if err != nil {
		return Thread{}, err
	}
	return s.enrich(ctx, threadRecord{
		ID: row.ID, ListingID: row.ListingID, VariantID: row.VariantID,
		BuyerUserID: row.BuyerUserID, SellerUserID: row.SellerUserID,
		Title: row.Title, BuyerHandle: text(row.BuyerHandle), SellerHandle: text(row.SellerHandle),
		ListPricePKR: row.ListPricePkr, CurrentListPricePKR: row.CurrentListPricePkr,
		Status: row.Status, AcceptedOfferID: row.AcceptedOfferID, ListingAvailable: boolean(row.ListingAvailable),
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	})
}

func (s *Service) FetchSeller(ctx context.Context, sellerUserID, id uuid.UUID) (Thread, error) {
	if err := s.expire(ctx); err != nil {
		return Thread{}, err
	}
	row, err := s.db.Read().FetchNegotiationForSeller(ctx, store.FetchNegotiationForSellerParams{ID: id, SellerUserID: sellerUserID})
	if pg.IsNotFound(err) {
		return Thread{}, ErrNotFound
	}
	if err != nil {
		return Thread{}, err
	}
	return s.enrich(ctx, threadRecord{
		ID: row.ID, ListingID: row.ListingID, VariantID: row.VariantID,
		BuyerUserID: row.BuyerUserID, SellerUserID: row.SellerUserID,
		Title: row.Title, BuyerHandle: text(row.BuyerHandle), SellerHandle: text(row.SellerHandle),
		ListPricePKR: row.ListPricePkr, CurrentListPricePKR: row.CurrentListPricePkr,
		Status: row.Status, AcceptedOfferID: row.AcceptedOfferID, ListingAvailable: boolean(row.ListingAvailable),
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	})
}

func (s *Service) ActBuyer(ctx context.Context, buyerUserID, id uuid.UUID, input ActionInput) (Thread, error) {
	if err := s.act(ctx, buyerUserID, id, input, true); err != nil {
		return Thread{}, err
	}
	return s.FetchBuyer(ctx, buyerUserID, id)
}

func (s *Service) ActSeller(ctx context.Context, sellerUserID, id uuid.UUID, input ActionInput) (Thread, error) {
	if err := s.act(ctx, sellerUserID, id, input, false); err != nil {
		return Thread{}, err
	}
	return s.FetchSeller(ctx, sellerUserID, id)
}

func (s *Service) act(ctx context.Context, actorUserID, id uuid.UUID, input ActionInput, buyer bool) error {
	if input.ExpectedOfferID == uuid.Nil {
		return invalid("expected_offer_id", "required", "Refresh the offer before responding.")
	}
	var outcome error
	var notices []notification.Item
	err := s.db.Write(ctx, func(q *store.Queries) error {
		thread, err := q.LockNegotiationForActor(ctx, store.LockNegotiationForActorParams{ID: id, ActorUserID: actorUserID})
		if pg.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if buyer && thread.BuyerUserID != actorUserID || !buyer && thread.SellerUserID != actorUserID {
			return ErrNotFound
		}
		if thread.Status != string(StatusActive) {
			return ErrActionNotAllowed
		}
		if !boolean(thread.ListingAvailable) {
			return ErrListingUnavailable
		}
		proposal, err := q.FetchCurrentNegotiationOfferForUpdate(ctx, thread.ID)
		if pg.IsNotFound(err) {
			return ErrActionNotAllowed
		}
		if err != nil {
			return err
		}
		now := s.clock.Now()
		if !now.Before(proposal.ExpiresAt.Time) {
			if _, err = q.ExpireNegotiationOffer(ctx, store.ExpireNegotiationOfferParams{RespondedAt: timestamp(now), ID: proposal.ID, NegotiationID: thread.ID}); err != nil {
				return err
			}
			if _, err = q.ExpireNegotiation(ctx, store.ExpireNegotiationParams{UpdatedAt: timestamp(now), ID: thread.ID}); err != nil {
				return err
			}
			expiredNotices, err := s.createExpiryNotices(ctx, q, thread.ID, thread.BuyerUserID, thread.SellerUserID)
			if err != nil {
				return err
			}
			notices = append(notices, expiredNotices...)
			outcome = ErrExpired
			return nil
		}
		if proposal.ID != input.ExpectedOfferID {
			return ErrStale
		}

		var notice notification.Item
		switch input.Action {
		case ActionCounter:
			if proposal.ProposedByUserID == actorUserID {
				return ErrActionNotAllowed
			}
			if err := validateAmount(input.AmountPKR, thread.ListPricePkr); err != nil {
				return err
			}
			if input.AmountPKR == proposal.AmountPkr {
				return invalid("amount_pkr", "unchanged", "Enter a different counter offer.")
			}
			if _, err = q.SupersedeNegotiationOffer(ctx, store.SupersedeNegotiationOfferParams{RespondedAt: timestamp(now), ID: proposal.ID, NegotiationID: thread.ID}); err != nil {
				return stale(err)
			}
			counter, err := q.InsertNegotiationOffer(ctx, store.InsertNegotiationOfferParams{
				NegotiationID: thread.ID, ProposedByUserID: actorUserID, AmountPkr: input.AmountPKR,
				ExpiresAt: timestamp(now.Add(ProposalWindow)),
			})
			if err != nil {
				return err
			}
			if err = q.TouchNegotiation(ctx, store.TouchNegotiationParams{UpdatedAt: timestamp(now), ID: thread.ID}); err != nil {
				return err
			}
			notice, err = s.notifications.CreateWithin(ctx, q, notification.Draft{
				RecipientUserID: proposal.ProposedByUserID, Kind: notification.KindCounterReceived,
				Title: "New counteroffer", Body: fmt.Sprintf("The other party countered with PKR %d.", input.AmountPKR),
				ResourceKind: notification.ResourceNegotiation, ResourceID: thread.ID,
				Destination: negotiationDestination(thread, proposal.ProposedByUserID),
				DedupeKey:   "offer:" + counter.ID.String() + ":counter",
			})
			notices = append(notices, notice)
			return err

		case ActionAccept:
			if proposal.ProposedByUserID == actorUserID {
				return ErrActionNotAllowed
			}
			accepted, err := q.AcceptNegotiationOffer(ctx, store.AcceptNegotiationOfferParams{
				RespondedAt: timestamp(now), AcceptedExpiresAt: timestamp(now.Add(AcceptedCheckoutWindow)),
				ID: proposal.ID, NegotiationID: thread.ID,
			})
			if err != nil {
				return stale(err)
			}
			_, err = q.AcceptNegotiation(ctx, store.AcceptNegotiationParams{
				AcceptedOfferID: &accepted.ID, UpdatedAt: timestamp(now), ID: thread.ID,
			})
			if err = stale(err); err != nil {
				return err
			}
			notice, err = s.notifications.CreateWithin(ctx, q, notification.Draft{
				RecipientUserID: proposal.ProposedByUserID, Kind: notification.KindOfferAccepted,
				Title: "Offer accepted", Body: fmt.Sprintf("Your PKR %d offer was accepted.", proposal.AmountPkr),
				ResourceKind: notification.ResourceNegotiation, ResourceID: thread.ID,
				Destination: negotiationDestination(thread, proposal.ProposedByUserID),
				DedupeKey:   "offer:" + proposal.ID.String() + ":accepted",
			})
			notices = append(notices, notice)
			return err

		case ActionReject:
			if proposal.ProposedByUserID == actorUserID {
				return ErrActionNotAllowed
			}
			if _, err = q.RejectNegotiationOffer(ctx, store.RejectNegotiationOfferParams{RespondedAt: timestamp(now), ID: proposal.ID, NegotiationID: thread.ID}); err != nil {
				return stale(err)
			}
			_, err = q.RejectNegotiation(ctx, store.RejectNegotiationParams{UpdatedAt: timestamp(now), ID: thread.ID})
			if err = stale(err); err != nil {
				return err
			}
			notice, err = s.notifications.CreateWithin(ctx, q, notification.Draft{
				RecipientUserID: proposal.ProposedByUserID, Kind: notification.KindOfferDeclined,
				Title: "Offer declined", Body: "The other party declined this offer.",
				ResourceKind: notification.ResourceNegotiation, ResourceID: thread.ID,
				Destination: negotiationDestination(thread, proposal.ProposedByUserID),
				DedupeKey:   "offer:" + proposal.ID.String() + ":declined",
			})
			notices = append(notices, notice)
			return err

		case ActionWithdraw:
			if proposal.ProposedByUserID != actorUserID {
				return ErrActionNotAllowed
			}
			if _, err = q.WithdrawNegotiationOffer(ctx, store.WithdrawNegotiationOfferParams{RespondedAt: timestamp(now), ID: proposal.ID, NegotiationID: thread.ID}); err != nil {
				return stale(err)
			}
			_, err = q.WithdrawNegotiation(ctx, store.WithdrawNegotiationParams{UpdatedAt: timestamp(now), ID: thread.ID})
			if err = stale(err); err != nil {
				return err
			}
			recipient := thread.SellerUserID
			if actorUserID == thread.SellerUserID {
				recipient = thread.BuyerUserID
			}
			notice, err = s.notifications.CreateWithin(ctx, q, notification.Draft{
				RecipientUserID: recipient, Kind: notification.KindOfferWithdrawn,
				Title: "Offer withdrawn", Body: "The other party withdrew their offer.",
				ResourceKind: notification.ResourceNegotiation, ResourceID: thread.ID,
				Destination: negotiationDestination(thread, recipient),
				DedupeKey:   "offer:" + proposal.ID.String() + ":withdrawn",
			})
			notices = append(notices, notice)
			return err
		default:
			return ErrActionNotAllowed
		}
	})
	if err != nil {
		return err
	}
	s.notifications.Publish(notices...)
	return outcome
}

func (s *Service) expire(ctx context.Context) error {
	var notices []notification.Item
	err := s.db.Write(ctx, func(q *store.Queries) error {
		rows, err := q.ExpireNegotiations(ctx, timestamp(s.clock.Now()))
		if err != nil {
			return err
		}
		for _, row := range rows {
			created, createErr := s.createExpiryNotices(ctx, q, row.ID, row.BuyerUserID, row.SellerUserID)
			if createErr != nil {
				return createErr
			}
			notices = append(notices, created...)
		}
		return nil
	})
	if err == nil {
		s.notifications.Publish(notices...)
	}
	return err
}

func (s *Service) createExpiryNotices(ctx context.Context, q *store.Queries, id, buyerID, sellerID uuid.UUID) ([]notification.Item, error) {
	drafts := []notification.Draft{
		{RecipientUserID: buyerID, Kind: notification.KindOfferExpired, Title: "Offer expired", Body: "This offer conversation expired without an agreement.", ResourceKind: notification.ResourceNegotiation, ResourceID: id, Destination: "/offers/" + id.String(), DedupeKey: "negotiation:" + id.String() + ":expired:buyer"},
		{RecipientUserID: sellerID, Kind: notification.KindOfferExpired, Title: "Offer expired", Body: "This offer conversation expired without an agreement.", ResourceKind: notification.ResourceNegotiation, ResourceID: id, Destination: "/listings/offers/" + id.String(), DedupeKey: "negotiation:" + id.String() + ":expired:seller"},
	}
	items := make([]notification.Item, 0, len(drafts))
	for _, draft := range drafts {
		item, err := s.notifications.CreateWithin(ctx, q, draft)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

type threadRecord struct {
	ID, ListingID, VariantID, BuyerUserID, SellerUserID uuid.UUID
	Title, BuyerHandle, SellerHandle, Status            string
	ListPricePKR, CurrentListPricePKR                   int64
	AcceptedOfferID                                     *uuid.UUID
	ListingAvailable                                    bool
	CreatedAt, UpdatedAt                                time.Time
}

func (s *Service) enrich(ctx context.Context, row threadRecord) (Thread, error) {
	offers, err := s.db.Read().ListNegotiationOffers(ctx, row.ID)
	if err != nil {
		return Thread{}, err
	}
	item := Thread{
		ID: row.ID, ListingID: row.ListingID, VariantID: row.VariantID,
		BuyerUserID: row.BuyerUserID, SellerUserID: row.SellerUserID,
		Title: row.Title, BuyerHandle: row.BuyerHandle, SellerHandle: row.SellerHandle,
		ListPricePKR: row.ListPricePKR, CurrentListPricePKR: row.CurrentListPricePKR,
		Status: Status(row.Status), AcceptedOfferID: row.AcceptedOfferID,
		ListingAvailable: row.ListingAvailable,
		CreatedAt:        row.CreatedAt, UpdatedAt: row.UpdatedAt,
		Proposals: make([]Proposal, 0, len(offers)),
	}
	for _, offer := range offers {
		proposer := ProposerSeller
		if offer.ProposedByUserID == row.BuyerUserID {
			proposer = ProposerBuyer
		}
		item.Proposals = append(item.Proposals, Proposal{
			ID: offer.ID, AmountPKR: offer.AmountPkr, ProposedBy: proposer,
			Status: ProposalStatus(offer.Status), ExpiresAt: offer.ExpiresAt.Time,
			AcceptedExpiresAt: optionalTime(offer.AcceptedExpiresAt), CreatedAt: offer.CreatedAt.Time,
		})
	}
	return item, nil
}

func validateAmount(amount, listPrice int64) error {
	if amount < MinimumOfferPKR {
		return invalid("amount_pkr", "minimum", "Offer at least PKR 100.")
	}
	if amount >= listPrice {
		return invalid("amount_pkr", "below_list_price", "Offers must be lower than the current asking price. Use Buy now for the full price.")
	}
	return nil
}

func invalid(field, code, message string) error {
	return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: code, Message: message}}}
}

func stale(err error) error {
	if pg.IsNotFound(err) {
		return ErrStale
	}
	return err
}

func timestamp(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func optionalTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func boolean(value *bool) bool {
	return value != nil && *value
}

func negotiationDestination(thread store.LockNegotiationForActorRow, userID uuid.UUID) string {
	if thread.BuyerUserID == userID {
		return "/offers/" + thread.ID.String()
	}
	return "/listings/offers/" + thread.ID.String()
}

func (s Status) String() string { return string(s) }
