package account

import (
	"errors"
	"fmt"
	"time"

	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

// Problem is one thing wrong with one field.
//
// Operations that can be partly valid return every problem at once. A seller who
// left all three term acceptances unticked sees three, not the first — fixing
// one at a time across three round trips on a 3G connection is the difference
// between finishing signup and abandoning it.
type Problem = validation.Problem

// Invalid carries a collected set of problems.
type Invalid = validation.Invalid

func invalid(problems ...Problem) error {
	return validation.InvalidIfAny(problems...)
}

// RateLimited is separate from Invalid because the caller's remedy is to wait,
// not to change the input, and the wait is the useful part of the response.
type RateLimited struct {
	RetryAfter time.Duration
	Reason     string
}

func (e RateLimited) Error() string {
	return fmt.Sprintf("rate limited (%s), retry after %s", e.Reason, e.RetryAfter)
}

// Conditions that are not about a field, where there is exactly one thing wrong.
var (
	// ErrAccountClosed is returned when a number belongs to a deleted account.
	// The number stays locked to it: Pakistani SIMs are recycled, and inheriting
	// a stranger's purchase history is worse than a support ticket.
	ErrAccountClosed = errors.New("account: this number belongs to a closed account")

	// ErrAlreadySelling means a sellers row exists. Selling is a capability, and
	// enabling it twice is a client bug worth surfacing rather than absorbing.
	ErrAlreadySelling = errors.New("account: this account already sells")

	// ErrProfileIncomplete means Stage 1.3 has not run. A seller with no handle
	// has no identity to show a buyer.
	ErrProfileIncomplete = errors.New("account: choose a handle before selling")

	// ErrNoSession covers absent, expired, revoked, and belonging-to-a-deleted-
	// account. The distinction is not useful to the caller and is a probe signal
	// if returned.
	ErrNoSession = errors.New("account: no valid session")
)
