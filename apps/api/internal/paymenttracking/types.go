// Package paymenttracking records manual seller payouts and buyer refunds.
// It never moves money or stores payment credentials.
package paymenttracking

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/prelovedpk/preloved/apps/api/internal/money"
)

var (
	ErrNotSeller            = errors.New("seller account required")
	ErrForbidden            = errors.New("operations access required")
	ErrNotFound             = errors.New("manual payment not found")
	ErrActionNotAllowed     = errors.New("manual payment action not allowed")
	ErrInsufficientEarnings = errors.New("insufficient available earnings")
	// ErrPayoutDestinationMissing is its own error, not a validation problem on
	// the amount: the seller's next action is to add a destination, and the
	// amount they typed was fine.
	ErrPayoutDestinationMissing = errors.New("payout destination required before payout")
)

// DestinationSnapshot is where operations was told to send one payout. It is
// copied onto the payout row at request time, so a later edit to the seller's
// destination cannot redirect a transfer already in the queue.
type DestinationSnapshot struct {
	Kind              string
	AccountHolderName string
	AccountIdentifier string
	BankName          string
	MaskedIdentifier  string
}

type Summary struct {
	Held      money.Paisa
	Available money.Paisa
	Requested money.Paisa
	Paid      money.Paisa
	Payouts   []Payout
}

type Payout struct {
	ID              uuid.UUID
	SellerUserID    uuid.UUID
	Amount          money.Paisa
	Status          string
	ManualReference string
	Note            string
	RequestedAt     time.Time
	ProcessedAt     *time.Time
	Destination     DestinationSnapshot
}

type Refund struct {
	ID              uuid.UUID
	OrderID         uuid.UUID
	BuyerUserID     uuid.UUID
	Amount          money.Paisa
	Status          string
	ManualReference string
	Note            string
	RequestedAt     time.Time
	ProcessedAt     *time.Time
}

type Queues struct {
	Payouts []Payout
	Refunds []Refund
}

type Decision struct {
	Action          string
	ManualReference string
	Note            string
}
