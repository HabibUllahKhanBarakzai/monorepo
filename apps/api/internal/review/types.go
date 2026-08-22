// Package review owns transaction-verified buyer reviews and seller reputation.
package review

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound         = errors.New("review not found")
	ErrNotEligible      = errors.New("order is not eligible for review")
	ErrAlreadySubmitted = errors.New("review already submitted")
	ErrForbidden        = errors.New("operations access required")
	ErrActionNotAllowed = errors.New("review action not allowed")
)

type Draft struct {
	Rating    int16
	Comment   string
	Anonymous bool
}
type Item struct {
	ID             uuid.UUID
	OrderID        uuid.UUID
	ReviewerUserID uuid.UUID
	SellerUserID   uuid.UUID
	ReviewerHandle string
	SellerHandle   string
	ItemTitle      string
	Rating         int16
	Comment        string
	Anonymous      bool
	Status         string
	ModerationNote string
	CreatedAt      time.Time
	ModeratedAt    *time.Time
}
type Reputation struct {
	ItemsSold     int64
	AverageRating float64
	ReviewCount   int64
	Histogram     map[int]int64
}
type SellerProfile struct {
	UserID         uuid.UUID
	Handle         string
	JoinedAt       time.Time
	Kind           string
	City           string
	StorefrontName string
	StorefrontBio  string
	Reputation     Reputation
	Reviews        []Item
}
type ModerationDecision struct {
	Action string
	Note   string
}
