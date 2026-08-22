package listingintake

import "errors"

var (
	ErrNotFound       = errors.New("listing intake session not found")
	ErrNotSeller      = errors.New("seller capability required")
	ErrTurnConflict   = errors.New("listing intake turn conflicts with session state")
	ErrTurnInProgress = errors.New("listing intake turn is already being processed")
	ErrModelResponse  = errors.New("listing model returned an invalid response")
)
