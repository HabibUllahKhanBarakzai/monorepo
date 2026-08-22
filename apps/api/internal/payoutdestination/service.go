package payoutdestination

import (
	"context"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

type Service struct {
	db *pg.DB
}

func NewService(db *pg.DB) *Service { return &Service{db: db} }

// Readiness answers "what still stands between this seller and a payout".
func (s *Service) Readiness(ctx context.Context, sellerUserID uuid.UUID) (Readiness, error) {
	row, err := s.db.Read().FetchPayoutReadiness(ctx, sellerUserID)
	if pg.IsNotFound(err) {
		return Readiness{}, ErrNotSeller
	}
	if err != nil {
		return Readiness{}, err
	}

	readiness := Readiness{
		// Phone verification is what the account's existence means: there is no
		// path to a users row that does not go through a verified OTP.
		PhoneVerified: true,
		CodEligible:   row.CompletedPrepaidOrders > 0,
	}
	if row.DestinationKind != nil {
		readiness.Destination = &Masked{
			Kind:              Kind(*row.DestinationKind),
			AccountHolderName: derefString(row.DestinationAccountHolder),
			BankName:          derefString(row.DestinationBankName),
			MaskedIdentifier:  derefString(row.DestinationMaskedIdentifier),
			UpdatedAt:         row.DestinationUpdatedAt.Time,
		}
	} else {
		readiness.Blockers = append(readiness.Blockers, BlockerDestinationUnset)
	}
	return readiness, nil
}

// Set stores or replaces the seller's single payout destination.
func (s *Service) Set(ctx context.Context, sellerUserID uuid.UUID, draft Draft) (Masked, error) {
	destination, err := Normalise(draft)
	if err != nil {
		return Masked{}, err
	}
	var saved store.PayoutDestination
	err = s.db.Write(ctx, func(q *store.Queries) error {
		if _, err := q.FetchSellerPaymentIdentity(ctx, sellerUserID); err != nil {
			if pg.IsNotFound(err) {
				return ErrNotSeller
			}
			return err
		}
		var writeErr error
		saved, writeErr = q.UpsertPayoutDestination(ctx, store.UpsertPayoutDestinationParams{
			SellerUserID: sellerUserID, Kind: string(destination.Kind),
			AccountHolderName: destination.AccountHolderName,
			AccountIdentifier: destination.AccountIdentifier,
			BankName:          nullable(destination.BankName),
			MaskedIdentifier:  destination.MaskedIdentifier,
		})
		return writeErr
	})
	if err != nil {
		return Masked{}, err
	}
	return from(saved).Masked(), nil
}

// Fetch returns the owner's own destination, including the full identifier, so a
// seller can confirm what they entered. It is the only route in the API that
// returns one, and it only ever returns the caller's own.
func (s *Service) Fetch(ctx context.Context, sellerUserID uuid.UUID) (Destination, error) {
	row, err := s.db.Read().FetchPayoutDestination(ctx, sellerUserID)
	if pg.IsNotFound(err) {
		return Destination{}, ErrNotSet
	}
	if err != nil {
		return Destination{}, err
	}
	return from(row), nil
}

func from(row store.PayoutDestination) Destination {
	return Destination{
		Kind: Kind(row.Kind), AccountHolderName: row.AccountHolderName,
		AccountIdentifier: row.AccountIdentifier, BankName: derefString(row.BankName),
		MaskedIdentifier: row.MaskedIdentifier, UpdatedAt: row.UpdatedAt.Time,
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
