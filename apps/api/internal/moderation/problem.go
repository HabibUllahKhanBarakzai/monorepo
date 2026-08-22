package moderation

import "errors"

var (
	ErrForbidden       = errors.New("moderation access required")
	ErrNotFound        = errors.New("listing review not found")
	ErrAlreadyReviewed = errors.New("listing was already reviewed")
)
