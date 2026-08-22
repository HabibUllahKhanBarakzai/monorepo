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
)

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
