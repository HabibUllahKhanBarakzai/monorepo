// Package order owns checkout, durable buyer orders, and the transition from
// reserved inventory to a provider-confirmed payment.
package order

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/money"
)

type Status string
type PaymentMethod string
type DeliveryMethod string
type FulfilmentMethod string
type DisputeReason string
type DisputeStatus string

const PaymentWindow = 15 * time.Minute

const (
	StatusPendingPayment    Status = "pending_payment"
	StatusPaid              Status = "paid"
	StatusCODConfirmed      Status = "cod_confirmed"
	StatusFulfilmentPlanned Status = "fulfilment_planned"
	StatusInTransit         Status = "in_transit"
	StatusDelivered         Status = "delivered"
	StatusCompleted         Status = "completed"
	StatusDisputed          Status = "disputed"
	StatusRefundPending     Status = "refund_pending"
	StatusRefunded          Status = "refunded"
	StatusReturned          Status = "returned"
	StatusPaymentFailed     Status = "payment_failed"
	StatusCancelled         Status = "cancelled"

	PaymentCard   PaymentMethod = "card"
	PaymentWallet PaymentMethod = "wallet"
	PaymentCOD    PaymentMethod = "cod"

	DeliveryHome   DeliveryMethod = "home_delivery"
	DeliveryPickup DeliveryMethod = "pickup_point"

	FulfilmentDropoff       FulfilmentMethod = "dropoff"
	FulfilmentCourierPickup FulfilmentMethod = "courier_pickup"
	FulfilmentSelfShip      FulfilmentMethod = "self_ship"

	DisputeNotAsDescribed  DisputeReason = "not_as_described"
	DisputeDamaged         DisputeReason = "damaged"
	DisputeMissingPieces   DisputeReason = "missing_pieces"
	DisputeAuthenticity    DisputeReason = "authenticity_concern"
	DisputeOpen            DisputeStatus = "open"
	DisputeResolvedRefund  DisputeStatus = "resolved_refund"
	DisputeResolvedRelease DisputeStatus = "resolved_release"
	DisputeWithdrawn       DisputeStatus = "withdrawn"
)

const InspectionWindow = 48 * time.Hour

const (
	BuyerProtectionRate money.BasisPoints = 500
	BuyerProtectionFlat money.Paisa       = 5_000
	HomeDeliveryFee     money.Paisa       = 25_000
	PickupDeliveryFee   money.Paisa       = 18_000
)

type Address struct {
	FirstName string
	LastName  string
	Line      string
	City      string
	Landmark  string
	Phone     string
}

type Draft struct {
	ListingID       uuid.UUID
	AcceptedOfferID *uuid.UUID
	IdempotencyKey  uuid.UUID
	PaymentMethod   PaymentMethod
	DeliveryMethod  DeliveryMethod
	Address         Address
}

type Item struct {
	ID                  uuid.UUID
	BuyerUserID         uuid.UUID
	SellerUserID        uuid.UUID
	ListingID           uuid.UUID
	VariantID           uuid.UUID
	Status              Status
	ItemTitle           string
	VariantName         string
	PaymentMethod       PaymentMethod
	DeliveryMethod      DeliveryMethod
	ItemPrice           money.Paisa
	DeliveryFee         money.Paisa
	BuyerProtectionFee  money.Paisa
	Total               money.Paisa
	Address             Address
	Provider            string
	PaymentAttemptID    uuid.UUID
	ProviderRedirectURL string
	PaidAt              *time.Time
	PaymentExpiresAt    time.Time
	NegotiationOfferID  *uuid.UUID
	CreatedAt           time.Time
	UpdatedAt           time.Time
	Fulfilment          *Fulfilment
	Dispute             *Dispute
	Refund              *Refund
	Review              *Review
	CanReview           bool
	COD                 *COD
	Events              []StatusEvent
}

type Refund struct {
	ID              uuid.UUID
	Amount          money.Paisa
	Status          string
	ManualReference string
	Note            string
	RequestedAt     time.Time
	ProcessedAt     *time.Time
}

type Review struct {
	ID        uuid.UUID
	Rating    int16
	Comment   string
	Anonymous bool
	Status    string
	CreatedAt time.Time
}

type COD struct {
	Advance             money.Paisa
	AmountDue           money.Paisa
	BuyerTrustCeiling   money.Paisa
	SellerCeiling       money.Paisa
	Status              string
	CollectionReference string
	ConfirmedAt         *time.Time
	CollectedAt         *time.Time
	ReturnedAt          *time.Time
	ReturnReason        string
}

type CODOption struct {
	Eligible          bool
	Reason            string
	Advance           money.Paisa
	AmountDue         money.Paisa
	BuyerTrustCeiling money.Paisa
	SellerCeiling     money.Paisa
}

type Fulfilment struct {
	Method              FulfilmentMethod
	Carrier             string
	TrackingNumber      string
	PickupWindow        string
	HandoverReference   string
	DeliveryCode        string
	PlannedAt           time.Time
	DispatchedAt        *time.Time
	DeliveredAt         *time.Time
	InspectionExpiresAt *time.Time
}

type Dispute struct {
	ID             uuid.UUID
	Reason         DisputeReason
	Explanation    string
	Status         DisputeStatus
	ResolutionNote string
	OpenedAt       time.Time
	ResolvedAt     *time.Time
}

type StatusEvent struct {
	From      *Status
	To        Status
	Source    string
	Reference string
	CreatedAt time.Time
}

type FulfilmentPlan struct {
	Method         FulfilmentMethod
	Carrier        string
	TrackingNumber string
	PickupWindow   string
}

type DisputeInput struct {
	Reason      DisputeReason
	Explanation string
}

type Resolution string

const (
	ResolutionRefund  Resolution = "refund_buyer"
	ResolutionRelease Resolution = "release_seller"
)

type HostedCheckoutRequest struct {
	OrderID        uuid.UUID
	AttemptID      uuid.UUID
	IdempotencyKey uuid.UUID
	Amount         money.Paisa
	PaymentMethod  PaymentMethod
}

type HostedCheckout struct {
	Reference         string
	RedirectURL       string
	AuthorizationHash []byte
}

// PaymentProvider owns payment credentials and returns a hosted URL. Preloved
// sends amounts and references only; card data never crosses this boundary.
type PaymentProvider interface {
	Name() string
	CreateHostedCheckout(context.Context, HostedCheckoutRequest) (HostedCheckout, error)
}
