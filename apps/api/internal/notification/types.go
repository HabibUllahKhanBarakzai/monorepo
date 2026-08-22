// Package notification owns durable in-app notices and live delivery hints.
package notification

import (
	"time"

	"github.com/google/uuid"
)

type Kind string

const (
	KindOfferReceived      Kind = "offer_received"
	KindCounterReceived    Kind = "counter_offer_received"
	KindOfferAccepted      Kind = "offer_accepted"
	KindOfferDeclined      Kind = "offer_declined"
	KindOfferWithdrawn     Kind = "offer_withdrawn"
	KindOfferExpired       Kind = "offer_expired"
	KindCompetingOfferLost Kind = "competing_offer_closed"
	KindPayoutPaid         Kind = "payout_paid"
	KindPayoutFailed       Kind = "payout_failed"
	KindRefundPending      Kind = "refund_pending"
	KindRefundPaid         Kind = "refund_paid"
	KindRefundFailed       Kind = "refund_failed"
	KindReviewReceived     Kind = "review_received"
)

type ResourceKind string

const (
	ResourceNegotiation ResourceKind = "negotiation"
	ResourceListing     ResourceKind = "listing"
	ResourceOrder       ResourceKind = "order"
	ResourcePayout      ResourceKind = "payout"
	ResourceRefund      ResourceKind = "refund"
)

type Draft struct {
	RecipientUserID uuid.UUID
	Kind            Kind
	Title           string
	Body            string
	ResourceKind    ResourceKind
	ResourceID      uuid.UUID
	Destination     string
	DedupeKey       string
}

type Item struct {
	ID              uuid.UUID
	RecipientUserID uuid.UUID
	Kind            Kind
	Title           string
	Body            string
	ResourceKind    ResourceKind
	ResourceID      uuid.UUID
	Destination     string
	ReadAt          *time.Time
	CreatedAt       time.Time
}

type Event struct {
	Notification Item  `json:"notification"`
	UnreadCount  int64 `json:"unread_count"`
}
