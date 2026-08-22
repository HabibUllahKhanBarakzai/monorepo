// Package account owns identity, authentication and the seller capability.
//
// The structural rule this package exists to enforce: selling is a capability,
// not a user type. Every account can buy from the moment it exists; a Seller
// value being non-nil is what enables listing. There is no buyer role, because a
// woman who buys a preloved outfit and sells last season's cannot be made to
// hold two accounts.
package account

import (
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/money"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

type Locale string
type StaffRole string

const (
	English Locale = "en"
	Urdu    Locale = "ur"

	StaffAdmin StaffRole = "admin"
)

func (l Locale) Supported() bool { return l == English || l == Urdu }

type SellerKind string

const (
	Solo     SellerKind = "solo"
	Boutique SellerKind = "boutique"
)

func (k SellerKind) Known() bool { return k == Solo || k == Boutique }

type TrustTier string

const (
	TierNew         TrustTier = "new"
	TierEstablished TrustTier = "established"
	TierTrusted     TrustTier = "trusted"
)

type FbrStatus string

const (
	Filer    FbrStatus = "filer"
	NonFiler FbrStatus = "non_filer"
	Unsure   FbrStatus = "unsure"
)

func (f FbrStatus) Known() bool { return f == Filer || f == NonFiler || f == Unsure }

type CnicState string

const (
	CnicNotSubmitted CnicState = "not_submitted"
	CnicSubmitted    CnicState = "submitted"
	CnicUnderReview  CnicState = "under_review"
	CnicVerified     CnicState = "verified"
	CnicRejected     CnicState = "rejected"
)

type Storefront struct {
	Name      string
	Slug      string
	Bio       *string
	LogoURL   *string
	BannerURL *string
}

type Seller struct {
	Kind       SellerKind
	City       string
	TrustTier  TrustTier
	CodEnabled bool
	CodCeiling money.Paisa
	Storefront *Storefront
	FbrStatus  *FbrStatus
	CreatedAt  time.Time
}

type CnicVerification struct {
	State           CnicState
	RejectionReason *string
	Last4           *string
}

// Verification is four independent axes, never one is_verified flag. Collapsing
// them loses the gating the whole trust architecture rests on: a seller can be
// phone-verified, listing actively, holding a completed sale, and still unable
// to withdraw. That is correct and intended.
type Verification struct {
	PhoneVerified        bool
	Cnic                 CnicVerification
	PayoutDestinationSet bool
	CodEligible          bool
}

// Account is the read model behind SelfUser. It is assembled by one query, so a
// handler never has to know which table holds which axis.
type Account struct {
	ID           uuid.UUID
	Phone        Phone
	Handle       *string
	Locale       Locale
	LegalName    *string
	StaffRole    *StaffRole
	JoinedAt     time.Time
	Verification Verification
	Seller       *Seller
}

// ProfileComplete reports whether Stage 1.3 has run. Until it has, the account
// can browse and buy but has no identity to show a counterparty.
func (a Account) ProfileComplete() bool { return a.Handle != nil }

// Sells reports whether the seller capability is enabled.
func (a Account) Sells() bool { return a.Seller != nil }

func accountFrom(row store.FetchAccountRow) Account {
	account := Account{
		ID:        row.User.ID,
		Phone:     Phone(row.User.Phone),
		Handle:    row.User.Handle,
		Locale:    Locale(row.User.Locale),
		LegalName: row.User.LegalName,
		StaffRole: staffRole(row.User.StaffRole),
		JoinedAt:  row.User.CreatedAt.Time,
		Verification: Verification{
			// Phone verification is what the account's existence means: there is
			// no path to a users row that does not go through a verified OTP.
			PhoneVerified: true,
			Cnic: CnicVerification{
				State:           CnicState(row.CnicState),
				RejectionReason: row.CnicRejectionReason,
				Last4:           row.CnicLast4,
			},
			PayoutDestinationSet: row.PayoutDestinationSet,
			CodEligible:          row.CompletedPrepaidOrders > 0,
		},
	}

	if row.SellerKind == nil {
		return account
	}

	seller := Seller{
		Kind:      SellerKind(*row.SellerKind),
		TrustTier: TrustTier(derefOr(row.SellerTrustTier, string(TierNew))),
		CreatedAt: row.SellerCreatedAt.Time,
		FbrStatus: fbrStatus(row.SellerFbrStatus),
	}
	if row.SellerCity != nil {
		seller.City = *row.SellerCity
	}
	if row.SellerCodEnabled != nil {
		seller.CodEnabled = *row.SellerCodEnabled
	}
	if row.SellerCodCeilingPaisa != nil {
		seller.CodCeiling = money.Paisa(*row.SellerCodCeilingPaisa)
	}
	// The check constraint guarantees a boutique has both name and slug, so this
	// is a mapping branch rather than a validity check.
	if row.SellerStorefrontName != nil && row.SellerStorefrontSlug != nil {
		seller.Storefront = &Storefront{
			Name:      *row.SellerStorefrontName,
			Slug:      *row.SellerStorefrontSlug,
			Bio:       row.SellerStorefrontBio,
			LogoURL:   row.SellerLogoUrl,
			BannerURL: row.SellerBannerUrl,
		}
	}
	account.Seller = &seller
	return account
}

func staffRole(raw *string) *StaffRole {
	if raw == nil {
		return nil
	}
	role := StaffRole(*raw)
	return &role
}

func fbrStatus(raw *string) *FbrStatus {
	if raw == nil {
		return nil
	}
	status := FbrStatus(*raw)
	return &status
}

func derefOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}
