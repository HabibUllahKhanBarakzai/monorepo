package listing

import "errors"

var (
	ErrNotFound             = errors.New("listing not found")
	ErrNotSeller            = errors.New("seller capability required")
	ErrVersionConflict      = errors.New("listing changed since it was opened")
	ErrActionNotAllowed     = errors.New("listing action not allowed")
	ErrInventoryUnavailable = errors.New("listing inventory unavailable")
)
