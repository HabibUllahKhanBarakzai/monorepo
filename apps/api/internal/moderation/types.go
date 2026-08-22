// Package moderation owns staff review of seller listings.
package moderation

import (
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
)

type Decision string

const (
	DecisionApprove Decision = "approve"
	DecisionReject  Decision = "reject"
)

type DecisionInput struct {
	Decision Decision
	Note     string
}

type Summary struct {
	ID             uuid.UUID
	Title          string
	CategoryNameEn string
	PricePKR       int64
	SellerUserID   uuid.UUID
	SellerHandle   string
	CoverURL       *string
	SubmittedAt    time.Time
}

type Review struct {
	Listing      listing.Item
	SellerUserID uuid.UUID
	SellerHandle string
	SubmittedAt  time.Time
}
