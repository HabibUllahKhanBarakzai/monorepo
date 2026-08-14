package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

// problem is RFC 7807, extended with `problems` where an input can be partly
// valid.
type problem struct {
	Type              string               `json:"type"`
	Title             string               `json:"title"`
	Status            int                  `json:"status"`
	Detail            string               `json:"detail,omitempty"`
	RetryAfterSeconds int                  `json:"retry_after_seconds,omitempty"`
	Problems          []validation.Problem `json:"problems,omitempty"`
}

func writeProblem(w http.ResponseWriter, p problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	if p.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", itoa(p.RetryAfterSeconds))
	}
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// fail maps a domain error onto the wire.
//
// Every branch here is a deliberate decision about what the caller is told. The
// default branch is the important one: an unrecognised error is logged in full
// and reported as a bare 500, because a leaked internal message on an auth
// endpoint is how database schemas end up in bug bounty reports.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var invalid validation.Invalid
	var limited account.RateLimited

	switch {
	case errors.As(err, &invalid):
		writeProblem(w, problem{
			Type:     "https://preloved.pk/problems/invalid",
			Title:    "That cannot be accepted yet",
			Status:   http.StatusUnprocessableEntity,
			Problems: invalid.Problems,
		})

	case errors.As(err, &limited):
		seconds := int(limited.RetryAfter.Seconds()) + 1
		writeProblem(w, problem{
			Type:              "https://preloved.pk/problems/rate-limited",
			Title:             "Too many attempts",
			Status:            http.StatusTooManyRequests,
			Detail:            "Wait a moment and try again.",
			RetryAfterSeconds: seconds,
		})

	case errors.Is(err, account.ErrNoSession):
		writeProblem(w, problem{
			Type:   "https://preloved.pk/problems/unauthenticated",
			Title:  "Sign in to continue",
			Status: http.StatusUnauthorized,
		})

	case errors.Is(err, account.ErrAccountClosed):
		writeProblem(w, problem{
			Type:   "https://preloved.pk/problems/account-closed",
			Title:  "This account is closed",
			Status: http.StatusForbidden,
			Detail: "This number belongs to a closed account. Contact support to reopen it.",
		})

	case errors.Is(err, account.ErrAlreadySelling):
		writeProblem(w, problem{
			Type:   "https://preloved.pk/problems/already-selling",
			Title:  "You already sell on Preloved",
			Status: http.StatusConflict,
		})

	case errors.Is(err, account.ErrProfileIncomplete):
		writeProblem(w, problem{
			Type:   "https://preloved.pk/problems/profile-incomplete",
			Title:  "Choose a handle first",
			Status: http.StatusConflict,
			Detail: "Buyers see your handle, so it is needed before you can list.",
		})

	case errors.Is(err, listing.ErrNotSeller):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-a-seller", Title: "Start selling first", Status: http.StatusForbidden})

	case errors.Is(err, listing.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Listing not found", Status: http.StatusNotFound})

	case errors.Is(err, listing.ErrVersionConflict):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/version-conflict", Title: "This listing changed", Status: http.StatusConflict, Detail: "Refresh the page before saving again."})

	case errors.Is(err, listing.ErrActionNotAllowed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/action-not-allowed", Title: "That action is not available", Status: http.StatusConflict})

	case errors.Is(err, listing.ErrInventoryUnavailable):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/inventory-unavailable", Title: "That quantity is no longer available", Status: http.StatusConflict})

	default:
		s.log.Error("unhandled request failure",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Any("error", err))
		writeProblem(w, problem{
			Type:   "https://preloved.pk/problems/internal",
			Title:  "Something went wrong",
			Status: http.StatusInternalServerError,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// decode reads a JSON body, rejecting unknown fields so that a client sending
// `storefront_name` where the contract says `storefront.name` gets told, rather
// than silently creating a nameless boutique.
func decode[T any](r *http.Request) (T, error) {
	var body T
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return body, validation.Invalid{Problems: []validation.Problem{{
			Field:   "body",
			Code:    "malformed",
			Message: "The request body could not be read.",
		}}}
	}
	return body, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
