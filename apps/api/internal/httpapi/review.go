package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/review"
)

func (s *Server) submitOrderReview(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "orderID"))
	if err != nil {
		s.fail(w, r, malformedID("order_id"))
		return
	}
	body, err := decode[reviewDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.transactionReviews.Submit(r.Context(), userIDFrom(r.Context()), orderID, review.Draft{Rating: body.Rating, Comment: body.Comment, Anonymous: body.Anonymous})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, reviewFrom(item))
}

func (s *Server) fetchPublicSeller(w http.ResponseWriter, r *http.Request) {
	profile, err := s.transactionReviews.PublicSeller(r.Context(), chi.URLParam(r, "handle"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sellerProfileFrom(profile))
}

func (s *Server) listMaintenanceReviews(w http.ResponseWriter, r *http.Request) {
	items, err := s.transactionReviews.ListMaintenance(r.Context(), userIDFrom(r.Context()), r.URL.Query().Get("status"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]reviewBody, 0, len(items))
	for _, item := range items {
		body = append(body, reviewFrom(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"reviews": body})
}

func (s *Server) moderateReview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "reviewID"))
	if err != nil {
		s.fail(w, r, malformedID("review_id"))
		return
	}
	body, err := decode[reviewModerationBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.transactionReviews.Moderate(r.Context(), userIDFrom(r.Context()), id, review.ModerationDecision{Action: body.Action, Note: body.Note})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, reviewFrom(item))
}

type reviewDraftBody struct {
	Rating    int16  `json:"rating"`
	Comment   string `json:"comment"`
	Anonymous bool   `json:"anonymous"`
}
type reviewModerationBody struct {
	Action string `json:"action"`
	Note   string `json:"note"`
}
type reviewBody struct {
	ID             string  `json:"id"`
	OrderID        string  `json:"order_id"`
	ReviewerHandle string  `json:"reviewer_handle,omitempty"`
	SellerHandle   string  `json:"seller_handle,omitempty"`
	ItemTitle      string  `json:"item_title,omitempty"`
	Rating         int16   `json:"rating"`
	Comment        string  `json:"comment,omitempty"`
	Anonymous      bool    `json:"anonymous"`
	Status         string  `json:"status"`
	ModerationNote string  `json:"moderation_note,omitempty"`
	CreatedAt      string  `json:"created_at"`
	ModeratedAt    *string `json:"moderated_at"`
}
type reputationBody struct {
	ItemsSold     int64         `json:"items_sold"`
	AverageRating float64       `json:"average_rating"`
	ReviewCount   int64         `json:"review_count"`
	Histogram     map[int]int64 `json:"histogram"`
}
type sellerProfileBody struct {
	UserID         string         `json:"user_id"`
	Handle         string         `json:"handle"`
	JoinedAt       string         `json:"joined_at"`
	Kind           string         `json:"kind"`
	City           string         `json:"city"`
	StorefrontName string         `json:"storefront_name,omitempty"`
	StorefrontBio  string         `json:"storefront_bio,omitempty"`
	Reputation     reputationBody `json:"reputation"`
	Reviews        []reviewBody   `json:"reviews"`
}

func reviewFrom(item review.Item) reviewBody {
	return reviewBody{ID: item.ID.String(), OrderID: item.OrderID.String(), ReviewerHandle: item.ReviewerHandle, SellerHandle: item.SellerHandle, ItemTitle: item.ItemTitle, Rating: item.Rating, Comment: item.Comment, Anonymous: item.Anonymous, Status: item.Status, ModerationNote: item.ModerationNote, CreatedAt: rfc3339(item.CreatedAt), ModeratedAt: optionalRFC3339(item.ModeratedAt)}
}
func reputationFromReview(item review.Reputation) reputationBody {
	return reputationBody{ItemsSold: item.ItemsSold, AverageRating: item.AverageRating, ReviewCount: item.ReviewCount, Histogram: item.Histogram}
}
func sellerProfileFrom(item review.SellerProfile) sellerProfileBody {
	reviews := make([]reviewBody, 0, len(item.Reviews))
	for _, entry := range item.Reviews {
		reviews = append(reviews, reviewFrom(entry))
	}
	return sellerProfileBody{UserID: item.UserID.String(), Handle: item.Handle, JoinedAt: rfc3339(item.JoinedAt), Kind: item.Kind, City: item.City, StorefrontName: item.StorefrontName, StorefrontBio: item.StorefrontBio, Reputation: reputationFromReview(item.Reputation), Reviews: reviews}
}
