package httpapi

import (
	"net/http"
	"strings"

	"github.com/prelovedpk/preloved/apps/api/internal/moderation"
)

type moderationDecisionBody struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

type moderationSummaryBody struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	CategoryNameEn string  `json:"category_name_en"`
	PricePKR       int64   `json:"price_pkr"`
	SellerUserID   string  `json:"seller_user_id"`
	SellerHandle   string  `json:"seller_handle"`
	CoverURL       *string `json:"cover_url"`
	SubmittedAt    string  `json:"submitted_at"`
}

type moderationReviewBody struct {
	Listing      listingBody `json:"listing"`
	SellerUserID string      `json:"seller_user_id"`
	SellerHandle string      `json:"seller_handle"`
	SubmittedAt  string      `json:"submitted_at"`
}

func (s *Server) listPendingModerationListings(w http.ResponseWriter, r *http.Request) {
	items, err := s.reviews.ListPending(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]moderationSummaryBody, 0, len(items))
	for _, item := range items {
		body = append(body, moderationSummaryBody{
			ID: item.ID.String(), Title: item.Title, CategoryNameEn: item.CategoryNameEn,
			PricePKR: item.PricePKR, SellerUserID: item.SellerUserID.String(),
			SellerHandle: item.SellerHandle, CoverURL: item.CoverURL, SubmittedAt: rfc3339(item.SubmittedAt),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"listings": body})
}

func (s *Server) fetchPendingModerationListing(w http.ResponseWriter, r *http.Request) {
	listingID, ok := parseListingID(w, r, s)
	if !ok {
		return
	}
	review, err := s.reviews.FetchPending(r.Context(), userIDFrom(r.Context()), listingID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, moderationReviewBody{
		Listing: listingFrom(review.Listing), SellerUserID: review.SellerUserID.String(),
		SellerHandle: review.SellerHandle, SubmittedAt: rfc3339(review.SubmittedAt),
	})
}

func (s *Server) decidePendingModerationListing(w http.ResponseWriter, r *http.Request) {
	listingID, ok := parseListingID(w, r, s)
	if !ok {
		return
	}
	body, err := decode[moderationDecisionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.reviews.Decide(r.Context(), userIDFrom(r.Context()), listingID, moderation.DecisionInput{
		Decision: moderation.Decision(strings.TrimSpace(body.Decision)), Note: body.Note,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingFrom(item))
}
