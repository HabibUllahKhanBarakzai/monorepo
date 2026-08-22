// Package negotiation owns buyer/seller price proposals and accepted-price
// authority. Listing offers remain the public inventory and list-price model.
package negotiation

import (
	"time"

	"github.com/google/uuid"
)

const (
	ProposalWindow               = 48 * time.Hour
	AcceptedCheckoutWindow       = 24 * time.Hour
	MinimumOfferPKR        int64 = 100
)

type Status string

const (
	StatusActive      Status = "active"
	StatusAccepted    Status = "accepted"
	StatusRejected    Status = "rejected"
	StatusWithdrawn   Status = "withdrawn"
	StatusExpired     Status = "expired"
	StatusPurchased   Status = "purchased"
	StatusUnavailable Status = "unavailable"
)

type ProposalStatus string

const (
	ProposalPending         ProposalStatus = "pending"
	ProposalAccepted        ProposalStatus = "accepted"
	ProposalRejected        ProposalStatus = "rejected"
	ProposalWithdrawn       ProposalStatus = "withdrawn"
	ProposalSuperseded      ProposalStatus = "superseded"
	ProposalExpired         ProposalStatus = "expired"
	ProposalCheckoutPending ProposalStatus = "checkout_pending"
	ProposalPurchased       ProposalStatus = "purchased"
	ProposalUnavailable     ProposalStatus = "unavailable"
)

type Proposer string

const (
	ProposerBuyer  Proposer = "buyer"
	ProposerSeller Proposer = "seller"
)

type Action string

const (
	ActionCounter  Action = "counter"
	ActionAccept   Action = "accept"
	ActionReject   Action = "reject"
	ActionWithdraw Action = "withdraw"
)

type StartInput struct {
	ListingID uuid.UUID
	AmountPKR int64
}

type ActionInput struct {
	Action          Action
	ExpectedOfferID uuid.UUID
	AmountPKR       int64
}

type Proposal struct {
	ID                uuid.UUID
	AmountPKR         int64
	ProposedBy        Proposer
	Status            ProposalStatus
	ExpiresAt         time.Time
	AcceptedExpiresAt *time.Time
	CreatedAt         time.Time
}

type Thread struct {
	ID                  uuid.UUID
	ListingID           uuid.UUID
	VariantID           uuid.UUID
	BuyerUserID         uuid.UUID
	SellerUserID        uuid.UUID
	Title               string
	BuyerHandle         string
	SellerHandle        string
	ListPricePKR        int64
	CurrentListPricePKR int64
	Status              Status
	AcceptedOfferID     *uuid.UUID
	ListingAvailable    bool
	Proposals           []Proposal
	CreatedAt           time.Time
	UpdatedAt           time.Time
}
