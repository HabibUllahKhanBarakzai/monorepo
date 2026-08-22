package httpapi

import (
	"encoding/json"
	"time"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/listingintake"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
	"github.com/prelovedpk/preloved/apps/api/internal/negotiation"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/order"
)

// The wire types. These are hand-written for now and must match openapi.yaml;
// `make contracts` will generate them once oapi-codegen is wired into the build.
//
// selfUser and publicUser are separate types rather than one type with an
// optional legal_name. Modelled as one, that field eventually gets populated on
// a public endpoint; modelled as two, the leak is a compile error.

type otpRequestBody struct {
	Phone  string `json:"phone"`
	Locale string `json:"locale,omitempty"`
}

type otpChallengeBody struct {
	ChallengeID       string  `json:"challenge_id"`
	MaskedPhone       string  `json:"masked_phone"`
	ExpiresAt         string  `json:"expires_at"`
	ResendAvailableAt string  `json:"resend_available_at"`
	AttemptsRemaining int     `json:"attempts_remaining"`
	DevCode           *string `json:"dev_code,omitempty"`
}

type otpVerificationBody struct {
	ChallengeID string `json:"challenge_id"`
	Code        string `json:"code"`
}

type authenticationBody struct {
	NextStep string   `json:"next_step"`
	User     selfUser `json:"user"`
}

type profileCompletionBody struct {
	Handle string `json:"handle"`
	Locale string `json:"locale"`
}

type availabilityBody struct {
	Value       string   `json:"value"`
	Available   bool     `json:"available"`
	Reason      *string  `json:"reason"`
	Suggestions []string `json:"suggestions"`
}

type storefrontBody struct {
	Name      string  `json:"name"`
	Slug      string  `json:"slug"`
	Bio       *string `json:"bio"`
	LogoURL   *string `json:"logo_url"`
	BannerURL *string `json:"banner_url"`
}

type sellerTermsBody struct {
	ReplicaPolicy       bool `json:"replica_policy"`
	ConditionDisclosure bool `json:"condition_disclosure"`
	OnPlatformDealing   bool `json:"on_platform_dealing"`
}

type sellerRegistrationBody struct {
	Kind       string          `json:"kind"`
	City       string          `json:"city"`
	Terms      sellerTermsBody `json:"terms"`
	Storefront *storefrontBody `json:"storefront,omitempty"`
	FbrStatus  string          `json:"fbr_status,omitempty"`
}

type sellerBody struct {
	Kind            string          `json:"kind"`
	City            string          `json:"city"`
	TrustTier       string          `json:"trust_tier"`
	CodEnabled      bool            `json:"cod_enabled"`
	CodCeilingPaisa int64           `json:"cod_ceiling_paisa"`
	Storefront      *storefrontBody `json:"storefront"`
	FbrStatus       *string         `json:"fbr_status"`
	CreatedAt       string          `json:"created_at"`
}

type cnicBody struct {
	State           string  `json:"state"`
	RejectionReason *string `json:"rejection_reason"`
	CnicLast4       *string `json:"cnic_last4"`
}

type verificationBody struct {
	PhoneVerified        bool     `json:"phone_verified"`
	Cnic                 cnicBody `json:"cnic"`
	PayoutDestinationSet bool     `json:"payout_destination_set"`
	CodEligible          bool     `json:"cod_eligible"`
}

type selfUser struct {
	ID           string           `json:"id"`
	Phone        string           `json:"phone"`
	Handle       *string          `json:"handle"`
	Locale       string           `json:"locale"`
	LegalName    *string          `json:"legal_name"`
	StaffRole    *string          `json:"staff_role"`
	JoinedAt     string           `json:"joined_at"`
	Verification verificationBody `json:"verification"`
	Seller       *sellerBody      `json:"seller"`
}

// publicUser is what a counterparty sees. It has no field that could carry a
// legal name or a phone number, by construction.
type publicUser struct {
	ID             string  `json:"id"`
	Handle         string  `json:"handle"`
	JoinedAt       string  `json:"joined_at"`
	ItemsSold      int     `json:"items_sold"`
	SellerKind     *string `json:"seller_kind"`
	StorefrontName *string `json:"storefront_name"`
}

type cityBody struct {
	Code            string `json:"code"`
	NameEn          string `json:"name_en"`
	NameUr          string `json:"name_ur"`
	Province        string `json:"province"`
	CourierCoverage string `json:"courier_coverage"`
}

type orderAddressBody struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Line      string `json:"line"`
	City      string `json:"city"`
	Landmark  string `json:"landmark,omitempty"`
	Phone     string `json:"phone"`
}

type orderDraftBody struct {
	ListingID       string           `json:"listing_id"`
	AcceptedOfferID string           `json:"accepted_offer_id,omitempty"`
	IdempotencyKey  string           `json:"idempotency_key"`
	PaymentMethod   string           `json:"payment_method"`
	DeliveryMethod  string           `json:"delivery_method"`
	Address         orderAddressBody `json:"address"`
}

type negotiationStartBody struct {
	ListingID string `json:"listing_id"`
	AmountPKR int64  `json:"amount_pkr"`
}

type notificationBody struct {
	ID           string  `json:"id"`
	Kind         string  `json:"kind"`
	Title        string  `json:"title"`
	Body         string  `json:"body"`
	ResourceKind string  `json:"resource_kind"`
	ResourceID   string  `json:"resource_id"`
	Destination  string  `json:"destination"`
	ReadAt       *string `json:"read_at"`
	CreatedAt    string  `json:"created_at"`
}

type notificationCollectionBody struct {
	Notifications []notificationBody `json:"notifications"`
	UnreadCount   int64              `json:"unread_count"`
}

type notificationCountBody struct {
	UnreadCount int64 `json:"unread_count"`
}

type notificationEventBody struct {
	Notification notificationBody `json:"notification"`
	UnreadCount  int64            `json:"unread_count"`
}

func notificationFrom(item notification.Item) notificationBody {
	return notificationBody{
		ID: item.ID.String(), Kind: string(item.Kind), Title: item.Title, Body: item.Body,
		ResourceKind: string(item.ResourceKind), ResourceID: item.ResourceID.String(),
		Destination: item.Destination,
		ReadAt:      optionalRFC3339(item.ReadAt), CreatedAt: rfc3339(item.CreatedAt),
	}
}

func notificationsFrom(items []notification.Item) []notificationBody {
	body := make([]notificationBody, 0, len(items))
	for _, item := range items {
		body = append(body, notificationFrom(item))
	}
	return body
}

type negotiationActionBody struct {
	Action          string `json:"action"`
	ExpectedOfferID string `json:"expected_offer_id"`
	AmountPKR       int64  `json:"amount_pkr,omitempty"`
}

type negotiationProposalBody struct {
	ID                string  `json:"id"`
	AmountPKR         int64   `json:"amount_pkr"`
	ProposedBy        string  `json:"proposed_by"`
	Status            string  `json:"status"`
	ExpiresAt         string  `json:"expires_at"`
	AcceptedExpiresAt *string `json:"accepted_expires_at"`
	CreatedAt         string  `json:"created_at"`
}

type negotiationBody struct {
	ID                  string                    `json:"id"`
	ListingID           string                    `json:"listing_id"`
	VariantID           string                    `json:"variant_id"`
	Title               string                    `json:"title"`
	BuyerHandle         string                    `json:"buyer_handle"`
	SellerHandle        string                    `json:"seller_handle"`
	ListPricePKR        int64                     `json:"list_price_pkr"`
	CurrentListPricePKR int64                     `json:"current_list_price_pkr"`
	Status              string                    `json:"status"`
	AcceptedOfferID     *string                   `json:"accepted_offer_id"`
	ListingAvailable    bool                      `json:"listing_available"`
	Proposals           []negotiationProposalBody `json:"proposals"`
	CreatedAt           string                    `json:"created_at"`
	UpdatedAt           string                    `json:"updated_at"`
}

func negotiationFrom(thread negotiation.Thread) negotiationBody {
	body := negotiationBody{
		ID: thread.ID.String(), ListingID: thread.ListingID.String(), VariantID: thread.VariantID.String(),
		Title: thread.Title, BuyerHandle: thread.BuyerHandle, SellerHandle: thread.SellerHandle,
		ListPricePKR: thread.ListPricePKR, CurrentListPricePKR: thread.CurrentListPricePKR,
		Status: string(thread.Status), CreatedAt: rfc3339(thread.CreatedAt), UpdatedAt: rfc3339(thread.UpdatedAt),
		ListingAvailable: thread.ListingAvailable,
		Proposals:        make([]negotiationProposalBody, 0, len(thread.Proposals)),
	}
	if thread.AcceptedOfferID != nil {
		value := thread.AcceptedOfferID.String()
		body.AcceptedOfferID = &value
	}
	for _, proposal := range thread.Proposals {
		body.Proposals = append(body.Proposals, negotiationProposalBody{
			ID: proposal.ID.String(), AmountPKR: proposal.AmountPKR,
			ProposedBy: string(proposal.ProposedBy), Status: string(proposal.Status),
			ExpiresAt: rfc3339(proposal.ExpiresAt), AcceptedExpiresAt: optionalRFC3339(proposal.AcceptedExpiresAt),
			CreatedAt: rfc3339(proposal.CreatedAt),
		})
	}
	return body
}

type demoPaymentConfirmationBody struct {
	AttemptID string `json:"attempt_id"`
	Token     string `json:"token"`
}

type orderActionBody struct {
	Action              string `json:"action"`
	Method              string `json:"method"`
	Carrier             string `json:"carrier"`
	TrackingNumber      string `json:"tracking_number"`
	PickupWindow        string `json:"pickup_window"`
	Reason              string `json:"reason"`
	Explanation         string `json:"explanation"`
	Resolution          string `json:"resolution"`
	Note                string `json:"note"`
	CollectionReference string `json:"collection_reference"`
	ReturnReason        string `json:"return_reason"`
}

type codOptionBody struct {
	Eligible               bool   `json:"eligible"`
	Reason                 string `json:"reason"`
	AdvancePaisa           int64  `json:"advance_paisa"`
	AmountDuePaisa         int64  `json:"amount_due_paisa"`
	BuyerTrustCeilingPaisa int64  `json:"buyer_trust_ceiling_paisa"`
	SellerCeilingPaisa     int64  `json:"seller_ceiling_paisa"`
}

func codOptionFrom(option order.CODOption) codOptionBody {
	return codOptionBody{Eligible: option.Eligible, Reason: option.Reason, AdvancePaisa: int64(option.Advance), AmountDuePaisa: int64(option.AmountDue), BuyerTrustCeilingPaisa: int64(option.BuyerTrustCeiling), SellerCeilingPaisa: int64(option.SellerCeiling)}
}

type orderCODBody struct {
	AdvancePaisa           int64   `json:"advance_paisa"`
	AmountDuePaisa         int64   `json:"amount_due_paisa"`
	BuyerTrustCeilingPaisa int64   `json:"buyer_trust_ceiling_paisa"`
	SellerCeilingPaisa     int64   `json:"seller_ceiling_paisa"`
	Status                 string  `json:"status"`
	CollectionReference    string  `json:"collection_reference,omitempty"`
	ConfirmedAt            *string `json:"confirmed_at"`
	CollectedAt            *string `json:"collected_at"`
	ReturnedAt             *string `json:"returned_at"`
	ReturnReason           string  `json:"return_reason,omitempty"`
}

type orderFulfilmentBody struct {
	Method              string  `json:"method"`
	Carrier             string  `json:"carrier,omitempty"`
	TrackingNumber      string  `json:"tracking_number,omitempty"`
	PickupWindow        string  `json:"pickup_window,omitempty"`
	HandoverReference   string  `json:"handover_reference"`
	DeliveryCode        string  `json:"delivery_code,omitempty"`
	PlannedAt           string  `json:"planned_at"`
	DispatchedAt        *string `json:"dispatched_at"`
	DeliveredAt         *string `json:"delivered_at"`
	InspectionExpiresAt *string `json:"inspection_expires_at"`
}

type orderDisputeBody struct {
	ID             string  `json:"id"`
	Reason         string  `json:"reason"`
	Explanation    string  `json:"explanation"`
	Status         string  `json:"status"`
	ResolutionNote string  `json:"resolution_note,omitempty"`
	OpenedAt       string  `json:"opened_at"`
	ResolvedAt     *string `json:"resolved_at"`
}

type orderRefundBody struct {
	ID              string  `json:"id"`
	AmountPaisa     int64   `json:"amount_paisa"`
	Status          string  `json:"status"`
	ManualReference string  `json:"manual_reference,omitempty"`
	Note            string  `json:"note,omitempty"`
	RequestedAt     string  `json:"requested_at"`
	ProcessedAt     *string `json:"processed_at"`
}

type orderReviewBody struct {
	ID        string `json:"id"`
	Rating    int16  `json:"rating"`
	Comment   string `json:"comment,omitempty"`
	Anonymous bool   `json:"anonymous"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type orderEventBody struct {
	From      *string `json:"from"`
	To        string  `json:"to"`
	Source    string  `json:"source"`
	Reference string  `json:"reference,omitempty"`
	CreatedAt string  `json:"created_at"`
}

type orderBody struct {
	ID                   string               `json:"id"`
	ListingID            string               `json:"listing_id"`
	VariantID            string               `json:"variant_id"`
	NegotiationOfferID   *string              `json:"negotiation_offer_id"`
	Status               string               `json:"status"`
	ItemTitle            string               `json:"item_title"`
	VariantName          string               `json:"variant_name"`
	PaymentMethod        string               `json:"payment_method"`
	DeliveryMethod       string               `json:"delivery_method"`
	ItemPricePaisa       int64                `json:"item_price_paisa"`
	DeliveryFeePaisa     int64                `json:"delivery_fee_paisa"`
	BuyerProtectionPaisa int64                `json:"buyer_protection_paisa"`
	TotalPaisa           int64                `json:"total_paisa"`
	Address              *orderAddressBody    `json:"address,omitempty"`
	Provider             string               `json:"provider"`
	PaymentAttemptID     string               `json:"payment_attempt_id"`
	ProviderRedirectURL  string               `json:"provider_redirect_url,omitempty"`
	PaidAt               *string              `json:"paid_at"`
	PaymentExpiresAt     string               `json:"payment_expires_at"`
	CreatedAt            string               `json:"created_at"`
	UpdatedAt            string               `json:"updated_at"`
	Fulfilment           *orderFulfilmentBody `json:"fulfilment"`
	Dispute              *orderDisputeBody    `json:"dispute"`
	Refund               *orderRefundBody     `json:"refund"`
	Review               *orderReviewBody     `json:"review"`
	CanReview            bool                 `json:"can_review"`
	COD                  *orderCODBody        `json:"cod"`
	Events               []orderEventBody     `json:"events"`
}

func orderFrom(item order.Item) orderBody {
	body := orderBody{
		ID: item.ID.String(), ListingID: item.ListingID.String(), VariantID: item.VariantID.String(),
		Status: string(item.Status), ItemTitle: item.ItemTitle, VariantName: item.VariantName,
		PaymentMethod: string(item.PaymentMethod), DeliveryMethod: string(item.DeliveryMethod),
		ItemPricePaisa: int64(item.ItemPrice), DeliveryFeePaisa: int64(item.DeliveryFee),
		BuyerProtectionPaisa: int64(item.BuyerProtectionFee), TotalPaisa: int64(item.Total),
		Provider: item.Provider, PaymentAttemptID: item.PaymentAttemptID.String(),
		ProviderRedirectURL: item.ProviderRedirectURL, PaymentExpiresAt: rfc3339(item.PaymentExpiresAt),
		CreatedAt: rfc3339(item.CreatedAt), UpdatedAt: rfc3339(item.UpdatedAt), Events: make([]orderEventBody, 0, len(item.Events)), CanReview: item.CanReview,
	}
	if item.COD != nil {
		body.COD = &orderCODBody{AdvancePaisa: int64(item.COD.Advance), AmountDuePaisa: int64(item.COD.AmountDue), BuyerTrustCeilingPaisa: int64(item.COD.BuyerTrustCeiling), SellerCeilingPaisa: int64(item.COD.SellerCeiling), Status: item.COD.Status, CollectionReference: item.COD.CollectionReference, ConfirmedAt: optionalRFC3339(item.COD.ConfirmedAt), CollectedAt: optionalRFC3339(item.COD.CollectedAt), ReturnedAt: optionalRFC3339(item.COD.ReturnedAt), ReturnReason: item.COD.ReturnReason}
	}
	if item.NegotiationOfferID != nil {
		value := item.NegotiationOfferID.String()
		body.NegotiationOfferID = &value
	}
	body.Address = &orderAddressBody{FirstName: item.Address.FirstName, LastName: item.Address.LastName,
		Line: item.Address.Line, City: item.Address.City, Landmark: item.Address.Landmark, Phone: item.Address.Phone}
	if item.PaidAt != nil {
		paidAt := rfc3339(*item.PaidAt)
		body.PaidAt = &paidAt
	}
	if item.Fulfilment != nil {
		body.Fulfilment = &orderFulfilmentBody{Method: string(item.Fulfilment.Method), Carrier: item.Fulfilment.Carrier,
			TrackingNumber: item.Fulfilment.TrackingNumber, PickupWindow: item.Fulfilment.PickupWindow,
			HandoverReference: item.Fulfilment.HandoverReference, DeliveryCode: item.Fulfilment.DeliveryCode,
			PlannedAt: rfc3339(item.Fulfilment.PlannedAt), DispatchedAt: optionalRFC3339(item.Fulfilment.DispatchedAt),
			DeliveredAt: optionalRFC3339(item.Fulfilment.DeliveredAt), InspectionExpiresAt: optionalRFC3339(item.Fulfilment.InspectionExpiresAt)}
	}
	if item.Dispute != nil {
		body.Dispute = &orderDisputeBody{ID: item.Dispute.ID.String(), Reason: string(item.Dispute.Reason),
			Explanation: item.Dispute.Explanation, Status: string(item.Dispute.Status), ResolutionNote: item.Dispute.ResolutionNote,
			OpenedAt: rfc3339(item.Dispute.OpenedAt), ResolvedAt: optionalRFC3339(item.Dispute.ResolvedAt)}
	}
	if item.Refund != nil {
		body.Refund = &orderRefundBody{ID: item.Refund.ID.String(), AmountPaisa: int64(item.Refund.Amount), Status: item.Refund.Status,
			ManualReference: item.Refund.ManualReference, Note: item.Refund.Note, RequestedAt: rfc3339(item.Refund.RequestedAt), ProcessedAt: optionalRFC3339(item.Refund.ProcessedAt)}
	}
	if item.Review != nil {
		body.Review = &orderReviewBody{ID: item.Review.ID.String(), Rating: item.Review.Rating, Comment: item.Review.Comment,
			Anonymous: item.Review.Anonymous, Status: item.Review.Status, CreatedAt: rfc3339(item.Review.CreatedAt)}
	}
	for _, event := range item.Events {
		var from *string
		if event.From != nil {
			value := string(*event.From)
			from = &value
		}
		body.Events = append(body.Events, orderEventBody{From: from, To: string(event.To), Source: event.Source, Reference: event.Reference, CreatedAt: rfc3339(event.CreatedAt)})
	}
	return body
}

func sellerOrderFrom(item order.Item) orderBody {
	body := orderFrom(item)
	body.Address = nil
	body.ProviderRedirectURL = ""
	if body.Fulfilment != nil {
		body.Fulfilment.DeliveryCode = ""
	}
	return body
}

func optionalRFC3339(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := rfc3339(*value)
	return &formatted
}

func selfUserFrom(a account.Account) selfUser {
	var staffRole *string
	if a.StaffRole != nil {
		value := string(*a.StaffRole)
		staffRole = &value
	}
	return selfUser{
		ID:        a.ID.String(),
		Phone:     a.Phone.String(),
		Handle:    a.Handle,
		Locale:    string(a.Locale),
		LegalName: a.LegalName,
		StaffRole: staffRole,
		JoinedAt:  rfc3339(a.JoinedAt),
		Verification: verificationBody{
			PhoneVerified: a.Verification.PhoneVerified,
			Cnic: cnicBody{
				State:           string(a.Verification.Cnic.State),
				RejectionReason: a.Verification.Cnic.RejectionReason,
				CnicLast4:       a.Verification.Cnic.Last4,
			},
			PayoutDestinationSet: a.Verification.PayoutDestinationSet,
			CodEligible:          a.Verification.CodEligible,
		},
		Seller: sellerFrom(a.Seller),
	}
}

func sellerFrom(s *account.Seller) *sellerBody {
	if s == nil {
		return nil
	}
	body := sellerBody{
		Kind:            string(s.Kind),
		City:            s.City,
		TrustTier:       string(s.TrustTier),
		CodEnabled:      s.CodEnabled,
		CodCeilingPaisa: int64(s.CodCeiling),
		CreatedAt:       rfc3339(s.CreatedAt),
	}
	if s.FbrStatus != nil {
		status := string(*s.FbrStatus)
		body.FbrStatus = &status
	}
	if s.Storefront != nil {
		body.Storefront = &storefrontBody{
			Name:      s.Storefront.Name,
			Slug:      s.Storefront.Slug,
			Bio:       s.Storefront.Bio,
			LogoURL:   s.Storefront.LogoURL,
			BannerURL: s.Storefront.BannerURL,
		}
	}
	return &body
}

func availabilityFrom(result account.AvailabilityResult) availabilityBody {
	body := availabilityBody{
		Value:       result.Value,
		Available:   result.Available,
		Suggestions: result.Suggestions,
	}
	if result.Reason != account.Available {
		reason := string(result.Reason)
		body.Reason = &reason
	}
	if body.Suggestions == nil {
		body.Suggestions = []string{}
	}
	return body
}

func citiesBody() []cityBody {
	cities := make([]cityBody, 0, len(geo.Cities))
	for _, c := range geo.Cities {
		cities = append(cities, cityBody{
			Code:            c.Code,
			NameEn:          c.NameEn,
			NameUr:          c.NameUr,
			Province:        string(c.Province),
			CourierCoverage: string(c.Coverage),
		})
	}
	return cities
}

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

type mediaAssetBody struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	ByteSize    int64  `json:"byte_size"`
}

type listingDraftBody struct {
	CategoryID      string                     `json:"category_id"`
	Kind            string                     `json:"kind"`
	InventoryMode   string                     `json:"inventory_mode"`
	Quantity        int32                      `json:"quantity"`
	Title           string                     `json:"title"`
	Description     string                     `json:"description"`
	Flaws           string                     `json:"flaws"`
	Condition       string                     `json:"condition"`
	PricePKR        int64                      `json:"price_pkr"`
	City            string                     `json:"city"`
	MediaIDs        []string                   `json:"media_ids"`
	Attributes      map[string]json.RawMessage `json:"attributes"`
	Variants        []listingVariantDraftBody  `json:"variants,omitempty"`
	ExpectedVersion int32                      `json:"expected_version,omitempty"`
	CodEnabled      *bool                      `json:"cod_enabled"`
}

type listingVariantDraftBody struct {
	ID            string                     `json:"id,omitempty"`
	Name          string                     `json:"name"`
	InventoryMode string                     `json:"inventory_mode"`
	Quantity      int32                      `json:"quantity"`
	PricePKR      int64                      `json:"price_pkr"`
	Attributes    map[string]json.RawMessage `json:"attributes"`
}

type listingActionBody struct {
	Action string `json:"action"`
}

type listingMediumBody struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	AltText  string `json:"alt_text"`
	Position int32  `json:"position"`
}

type listingBody struct {
	ID                string                     `json:"id"`
	CategoryID        string                     `json:"category_id"`
	CategorySlug      string                     `json:"category_slug"`
	CategoryNameEn    string                     `json:"category_name_en"`
	Kind              string                     `json:"kind"`
	InventoryMode     string                     `json:"inventory_mode"`
	QuantityTotal     int32                      `json:"quantity_total"`
	Quantity          int32                      `json:"quantity"`
	QuantityAvailable int32                      `json:"quantity_available"`
	QuantityReserved  int32                      `json:"quantity_reserved"`
	Status            string                     `json:"status"`
	Title             string                     `json:"title"`
	Description       string                     `json:"description"`
	Flaws             string                     `json:"flaws"`
	Condition         string                     `json:"condition"`
	PricePKR          int64                      `json:"price_pkr"`
	City              string                     `json:"city"`
	ModerationNote    *string                    `json:"moderation_note"`
	Version           int32                      `json:"version"`
	Media             []listingMediumBody        `json:"media"`
	MediaIDs          []string                   `json:"media_ids"`
	Attributes        map[string]json.RawMessage `json:"attributes"`
	Variants          []listingVariantBody       `json:"variants"`
	CreatedAt         string                     `json:"created_at"`
	UpdatedAt         string                     `json:"updated_at"`
	Seller            *publicListingSellerBody   `json:"seller,omitempty"`
}

type publicListingSellerBody struct {
	UserID         string         `json:"user_id"`
	Handle         string         `json:"handle"`
	Kind           string         `json:"kind"`
	StorefrontName *string        `json:"storefront_name"`
	JoinedAt       string         `json:"joined_at"`
	Reputation     reputationBody `json:"reputation"`
}

type listingVariantBody struct {
	ID                string                     `json:"id"`
	Name              string                     `json:"name"`
	IsDefault         bool                       `json:"is_default"`
	InventoryMode     string                     `json:"inventory_mode"`
	Quantity          int32                      `json:"quantity"`
	QuantityTotal     int32                      `json:"quantity_total"`
	QuantityAvailable int32                      `json:"quantity_available"`
	QuantityReserved  int32                      `json:"quantity_reserved"`
	PricePKR          int64                      `json:"price_pkr"`
	Attributes        map[string]json.RawMessage `json:"attributes"`
}

type listingSummaryBody struct {
	ID                string  `json:"id"`
	CategoryNameEn    string  `json:"category_name_en"`
	InventoryMode     string  `json:"inventory_mode"`
	QuantityAvailable int32   `json:"quantity_available"`
	QuantityTotal     int32   `json:"quantity_total"`
	Status            string  `json:"status"`
	Title             string  `json:"title"`
	PricePKR          int64   `json:"price_pkr"`
	Version           int32   `json:"version"`
	CoverURL          *string `json:"cover_url"`
	UpdatedAt         string  `json:"updated_at"`
}

type publicListingSummaryBody struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	CategorySlug   string  `json:"category_slug"`
	CategoryNameEn string  `json:"category_name_en"`
	Condition      string  `json:"condition"`
	City           string  `json:"city"`
	PricePKR       int64   `json:"price_pkr"`
	Brand          *string `json:"brand"`
	CoverURL       *string `json:"cover_url"`
	PublishedAt    string  `json:"published_at"`
}

type attributeDefinitionBody struct {
	Key           string   `json:"key"`
	LabelEn       string   `json:"label_en"`
	LabelUr       string   `json:"label_ur"`
	Question      string   `json:"question"`
	ValueKind     string   `json:"value_kind"`
	AllowedValues []string `json:"allowed_values"`
	Unit          *string  `json:"unit"`
	Scope         string   `json:"scope"`
	Required      bool     `json:"required"`
}

type listingCategoryBody struct {
	ID     string                    `json:"id"`
	Slug   string                    `json:"slug"`
	NameEn string                    `json:"name_en"`
	NameUr string                    `json:"name_ur"`
	Fields []attributeDefinitionBody `json:"fields"`
}

type listingIntakeSessionDraftBody struct {
	CategoryID string `json:"category_id"`
}

type listingIntakeTurnDraftBody struct {
	TurnSeq       int32    `json:"turn_seq"`
	MessageID     string   `json:"message_id"`
	Text          *string  `json:"text"`
	MediaIDs      []string `json:"media_ids"`
	ConfirmFields []string `json:"confirm_fields"`
}

type listingIntakeSessionBody struct {
	ID           string                       `json:"id"`
	CategoryID   string                       `json:"category_id"`
	Fields       listingintake.Fields         `json:"fields"`
	StateVersion int32                        `json:"state_version"`
	NextTurnSeq  int32                        `json:"next_turn_seq"`
	Status       string                       `json:"status"`
	NextQuestion *listingintake.Question      `json:"next_question"`
	History      []listingintake.HistoryEntry `json:"history"`
	CreatedAt    string                       `json:"created_at"`
	UpdatedAt    string                       `json:"updated_at"`
}

type listingIntakeTurnBody struct {
	SessionID      string                  `json:"session_id"`
	TurnSeq        int32                   `json:"turn_seq"`
	NextTurnSeq    int32                   `json:"next_turn_seq"`
	StateVersion   int32                   `json:"state_version"`
	Fields         listingintake.Fields    `json:"fields"`
	Patches        []listingintake.Patch   `json:"patches"`
	NextQuestion   *listingintake.Question `json:"next_question"`
	ReadyForReview bool                    `json:"ready_for_review"`
	Degraded       bool                    `json:"degraded"`
	ErrorCode      *string                 `json:"error_code"`
}

func listingIntakeSessionFrom(session listingintake.Session) listingIntakeSessionBody {
	return listingIntakeSessionBody{
		ID: session.ID.String(), CategoryID: session.CategoryID.String(), Fields: session.Fields,
		StateVersion: session.StateVersion, NextTurnSeq: session.NextTurnSeq, Status: session.Status,
		NextQuestion: session.NextQuestion, History: session.History,
		CreatedAt: rfc3339(session.CreatedAt), UpdatedAt: rfc3339(session.UpdatedAt),
	}
}

func listingIntakeTurnFrom(result listingintake.TurnResult) listingIntakeTurnBody {
	return listingIntakeTurnBody{
		SessionID: result.SessionID.String(), TurnSeq: result.TurnSeq, NextTurnSeq: result.NextTurnSeq, StateVersion: result.StateVersion,
		Fields: result.Fields, Patches: result.Patches, NextQuestion: result.NextQuestion,
		ReadyForReview: result.ReadyForReview, Degraded: result.Degraded, ErrorCode: result.ErrorCode,
	}
}

func mediaAssetFrom(asset media.Asset) mediaAssetBody {
	return mediaAssetBody{ID: asset.ID.String(), URL: asset.URL, ContentType: asset.ContentType, ByteSize: asset.ByteSize}
}

func listingFrom(item listing.Item) listingBody {
	body := listingBody{
		ID: item.ID.String(), CategoryID: item.CategoryID.String(), CategorySlug: item.CategorySlug,
		CategoryNameEn: item.CategoryNameEn, Kind: string(item.Kind), InventoryMode: string(item.InventoryMode),
		QuantityTotal: item.QuantityTotal, Quantity: item.QuantityTotal, QuantityAvailable: item.QuantityAvailable, QuantityReserved: item.QuantityReserved,
		Status: string(item.Status), Title: item.Title, Description: item.Description, Flaws: item.Flaws,
		Condition: string(item.Condition), PricePKR: item.PricePKR, City: item.City,
		ModerationNote: item.ModerationNote, Version: item.Version, Media: []listingMediumBody{}, MediaIDs: []string{},
		Attributes: map[string]json.RawMessage{}, Variants: []listingVariantBody{},
		CreatedAt: rfc3339(item.CreatedAt), UpdatedAt: rfc3339(item.UpdatedAt),
	}
	if item.Seller != nil {
		body.Seller = &publicListingSellerBody{
			UserID: item.Seller.UserID.String(), Handle: item.Seller.Handle,
			Kind: item.Seller.Kind, StorefrontName: item.Seller.StorefrontName,
			JoinedAt: rfc3339(item.Seller.JoinedAt), Reputation: reputationBody{ItemsSold: item.Seller.Reputation.ItemsSold,
				AverageRating: item.Seller.Reputation.AverageRating, ReviewCount: item.Seller.Reputation.ReviewCount, Histogram: item.Seller.Reputation.Histogram},
		}
	}
	for _, medium := range item.Media {
		body.Media = append(body.Media, listingMediumBody{ID: medium.ID.String(), URL: medium.URL, AltText: medium.AltText, Position: medium.Position})
		body.MediaIDs = append(body.MediaIDs, medium.ID.String())
	}
	for _, attribute := range item.Attributes {
		body.Attributes[attribute.Key] = attribute.Value
	}
	for _, variant := range item.Variants {
		variantBody := listingVariantBody{
			ID: variant.ID.String(), Name: variant.Name, IsDefault: variant.IsDefault,
			InventoryMode: string(variant.InventoryMode), QuantityTotal: variant.QuantityTotal,
			Quantity:          variant.QuantityTotal,
			QuantityAvailable: variant.QuantityAvailable, QuantityReserved: variant.QuantityReserved,
			PricePKR: variant.PricePKR, Attributes: map[string]json.RawMessage{},
		}
		for _, attribute := range variant.Attributes {
			variantBody.Attributes[attribute.Key] = attribute.Value
		}
		body.Variants = append(body.Variants, variantBody)
	}
	return body
}
