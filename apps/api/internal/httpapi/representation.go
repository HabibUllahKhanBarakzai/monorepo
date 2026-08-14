package httpapi

import (
	"encoding/json"
	"time"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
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

func selfUserFrom(a account.Account) selfUser {
	return selfUser{
		ID:        a.ID.String(),
		Phone:     a.Phone.String(),
		Handle:    a.Handle,
		Locale:    string(a.Locale),
		LegalName: a.LegalName,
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
	PricePaisa      int64                      `json:"price_paisa"`
	City            string                     `json:"city"`
	MediaIDs        []string                   `json:"media_ids"`
	Attributes      map[string]json.RawMessage `json:"attributes"`
	Variants        []listingVariantDraftBody  `json:"variants,omitempty"`
	ExpectedVersion int32                      `json:"expected_version,omitempty"`
}

type listingVariantDraftBody struct {
	ID            string                     `json:"id,omitempty"`
	Name          string                     `json:"name"`
	InventoryMode string                     `json:"inventory_mode"`
	Quantity      int32                      `json:"quantity"`
	PricePaisa    int64                      `json:"price_paisa"`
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
	PricePaisa        int64                      `json:"price_paisa"`
	City              string                     `json:"city"`
	ModerationNote    *string                    `json:"moderation_note"`
	Version           int32                      `json:"version"`
	Media             []listingMediumBody        `json:"media"`
	MediaIDs          []string                   `json:"media_ids"`
	Attributes        map[string]json.RawMessage `json:"attributes"`
	Variants          []listingVariantBody       `json:"variants"`
	CreatedAt         string                     `json:"created_at"`
	UpdatedAt         string                     `json:"updated_at"`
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
	PricePaisa        int64                      `json:"price_paisa"`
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
	PricePaisa        int64   `json:"price_paisa"`
	Version           int32   `json:"version"`
	CoverURL          *string `json:"cover_url"`
	UpdatedAt         string  `json:"updated_at"`
}

type attributeDefinitionBody struct {
	Key       string  `json:"key"`
	LabelEn   string  `json:"label_en"`
	LabelUr   string  `json:"label_ur"`
	ValueKind string  `json:"value_kind"`
	Unit      *string `json:"unit"`
	Scope     string  `json:"scope"`
	Required  bool    `json:"required"`
}

type listingCategoryBody struct {
	ID     string                    `json:"id"`
	Slug   string                    `json:"slug"`
	NameEn string                    `json:"name_en"`
	NameUr string                    `json:"name_ur"`
	Fields []attributeDefinitionBody `json:"fields"`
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
		Condition: string(item.Condition), PricePaisa: item.PricePaisa, City: item.City,
		ModerationNote: item.ModerationNote, Version: item.Version, Media: []listingMediumBody{}, MediaIDs: []string{},
		Attributes: map[string]json.RawMessage{}, Variants: []listingVariantBody{},
		CreatedAt: rfc3339(item.CreatedAt), UpdatedAt: rfc3339(item.UpdatedAt),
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
			PricePaisa: variant.PricePaisa, Attributes: map[string]json.RawMessage{},
		}
		for _, attribute := range variant.Attributes {
			variantBody.Attributes[attribute.Key] = attribute.Value
		}
		body.Variants = append(body.Variants, variantBody)
	}
	return body
}
