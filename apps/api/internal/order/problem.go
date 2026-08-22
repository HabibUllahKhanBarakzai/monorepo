package order

import "errors"

var (
	ErrNotFound                 = errors.New("order not found")
	ErrListingUnavailable       = errors.New("listing is not available for checkout")
	ErrOwnListing               = errors.New("buyer cannot purchase their own listing")
	ErrAcceptedOfferUnavailable = errors.New("accepted offer is unavailable for checkout")
	ErrProviderUnavailable      = errors.New("payment provider unavailable")
	ErrInvalidProviderToken     = errors.New("invalid payment provider token")
	ErrForbidden                = errors.New("order access required")
	ErrActionNotAllowed         = errors.New("order action not allowed")
	ErrCODUnavailable           = errors.New("cash on delivery unavailable")
)
