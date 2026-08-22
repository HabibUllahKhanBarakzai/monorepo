package negotiation

import "errors"

var (
	ErrNotFound           = errors.New("negotiation not found")
	ErrOwnListing         = errors.New("buyer cannot negotiate on their own listing")
	ErrListingUnavailable = errors.New("listing is unavailable for negotiation")
	ErrAlreadyActive      = errors.New("an active negotiation already exists")
	ErrActionNotAllowed   = errors.New("negotiation action not allowed")
	ErrExpired            = errors.New("negotiation offer expired")
	ErrStale              = errors.New("negotiation changed")
)
