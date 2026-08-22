package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/listingintake"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
	"github.com/prelovedpk/preloved/apps/api/internal/moderation"
	"github.com/prelovedpk/preloved/apps/api/internal/negotiation"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/order"
	"github.com/prelovedpk/preloved/apps/api/internal/paymenttracking"
	"github.com/prelovedpk/preloved/apps/api/internal/payoutdestination"
	"github.com/prelovedpk/preloved/apps/api/internal/review"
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

	case errors.Is(err, listing.ErrNotSeller), errors.Is(err, listingintake.ErrNotSeller):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-a-seller", Title: "Start selling first", Status: http.StatusForbidden})

	case errors.Is(err, listing.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Listing not found", Status: http.StatusNotFound})

	case errors.Is(err, listing.ErrVersionConflict):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/version-conflict", Title: "This listing changed", Status: http.StatusConflict, Detail: "Refresh the page before saving again."})

	case errors.Is(err, listing.ErrActionNotAllowed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/action-not-allowed", Title: "That action is not available", Status: http.StatusConflict})

	case errors.Is(err, listing.ErrInventoryUnavailable):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/inventory-unavailable", Title: "That quantity is no longer available", Status: http.StatusConflict})

	case errors.Is(err, order.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Order not found", Status: http.StatusNotFound})

	case errors.Is(err, order.ErrListingUnavailable):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/inventory-unavailable", Title: "This item is no longer available", Status: http.StatusConflict, Detail: "Return to the listing and choose another item."})

	case errors.Is(err, order.ErrOwnListing):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/own-listing", Title: "You cannot buy your own listing", Status: http.StatusConflict})

	case errors.Is(err, order.ErrAcceptedOfferUnavailable):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/accepted-offer-unavailable", Title: "That accepted offer is no longer available", Status: http.StatusConflict, Detail: "Open your offers and refresh before checking out."})

	case errors.Is(err, negotiation.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Offer conversation not found", Status: http.StatusNotFound})

	case errors.Is(err, negotiation.ErrOwnListing):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/own-listing", Title: "You cannot make an offer on your own listing", Status: http.StatusConflict})

	case errors.Is(err, negotiation.ErrListingUnavailable):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/inventory-unavailable", Title: "This item is no longer available", Status: http.StatusConflict})

	case errors.Is(err, negotiation.ErrAlreadyActive):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/negotiation-active", Title: "You already have an active offer for this item", Status: http.StatusConflict, Detail: "Open your offers to continue that conversation."})

	case errors.Is(err, negotiation.ErrExpired):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/offer-expired", Title: "That offer has expired", Status: http.StatusConflict, Detail: "Return to the item to make a new offer."})

	case errors.Is(err, negotiation.ErrStale):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/negotiation-changed", Title: "This offer changed", Status: http.StatusConflict, Detail: "Refresh before responding."})

	case errors.Is(err, negotiation.ErrActionNotAllowed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/negotiation-action-not-allowed", Title: "That offer action is not available", Status: http.StatusConflict, Detail: "Refresh the conversation before trying again."})

	case errors.Is(err, notification.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Notification not found", Status: http.StatusNotFound})

	case errors.Is(err, order.ErrProviderUnavailable):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/payment-provider-unavailable", Title: "Secure payment is temporarily unavailable", Status: http.StatusServiceUnavailable, Detail: "Your card was not charged. Try again in a moment."})

	case errors.Is(err, order.ErrInvalidProviderToken):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/provider-confirmation-invalid", Title: "Payment confirmation was not accepted", Status: http.StatusForbidden})

	case errors.Is(err, order.ErrForbidden):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/operations-forbidden", Title: "Operations access required", Status: http.StatusForbidden})

	case errors.Is(err, order.ErrActionNotAllowed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/order-action-not-allowed", Title: "That order action is not available", Status: http.StatusConflict, Detail: "Refresh the order before trying again."})

	case errors.Is(err, paymenttracking.ErrNotSeller):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-a-seller", Title: "Start selling first", Status: http.StatusForbidden})

	case errors.Is(err, paymenttracking.ErrForbidden):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/operations-forbidden", Title: "Operations access required", Status: http.StatusForbidden})

	case errors.Is(err, paymenttracking.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Payment record not found", Status: http.StatusNotFound})

	case errors.Is(err, paymenttracking.ErrInsufficientEarnings):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/insufficient-earnings", Title: "That amount is not available", Status: http.StatusConflict, Detail: "Refresh your earnings before requesting a payout."})

	case errors.Is(err, paymenttracking.ErrPayoutDestinationMissing):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/payout-destination-missing", Title: "Add a payout destination first", Status: http.StatusConflict, Detail: "Tell us where to send the money before requesting a payout."})

	case errors.Is(err, payoutdestination.ErrNotSeller):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-a-seller", Title: "Start selling first", Status: http.StatusForbidden})

	case errors.Is(err, payoutdestination.ErrNotSet):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "No payout destination yet", Status: http.StatusNotFound, Detail: "Add one before requesting a payout."})

	case errors.Is(err, media.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Image not found", Status: http.StatusNotFound})

	case errors.Is(err, paymenttracking.ErrActionNotAllowed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/payment-action-not-allowed", Title: "That payment action is not available", Status: http.StatusConflict})

	case errors.Is(err, review.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Review or seller not found", Status: http.StatusNotFound})

	case errors.Is(err, review.ErrNotEligible):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/review-not-eligible", Title: "This order cannot be reviewed yet", Status: http.StatusConflict, Detail: "Reviews unlock after the order is completed."})

	case errors.Is(err, review.ErrAlreadySubmitted):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/review-exists", Title: "You already reviewed this order", Status: http.StatusConflict})

	case errors.Is(err, review.ErrForbidden):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/operations-forbidden", Title: "Operations access required", Status: http.StatusForbidden})

	case errors.Is(err, review.ErrActionNotAllowed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/review-action-not-allowed", Title: "That review action is not available", Status: http.StatusConflict})

	case errors.Is(err, moderation.ErrForbidden):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/moderation-forbidden", Title: "Moderation access required", Status: http.StatusForbidden})

	case errors.Is(err, moderation.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Listing review not found", Status: http.StatusNotFound})

	case errors.Is(err, moderation.ErrAlreadyReviewed):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/already-reviewed", Title: "This listing was already reviewed", Status: http.StatusConflict})

	case errors.Is(err, listingintake.ErrNotFound):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Listing conversation not found", Status: http.StatusNotFound})

	case errors.Is(err, listingintake.ErrTurnConflict):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/listing-intake-conflict", Title: "This conversation changed", Status: http.StatusConflict, Detail: "Refresh the listing conversation before sending another message."})

	case errors.Is(err, listingintake.ErrTurnInProgress):
		writeProblem(w, problem{Type: "https://preloved.pk/problems/listing-intake-processing", Title: "That message is still being processed", Status: http.StatusConflict, Detail: "Wait a moment and retry the same message.", RetryAfterSeconds: 2})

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
