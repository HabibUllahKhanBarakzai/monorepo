package httpapi

import (
	"net/http"

	"github.com/prelovedpk/preloved/apps/api/internal/marketplacesearch"
)

type marketplaceSearchDraftBody struct {
	Query     string `json:"query"`
	Condition string `json:"condition,omitempty"`
}

type marketplaceSearchBody struct {
	Interpretation marketplacesearch.Interpretation `json:"interpretation"`
	Listings       []publicListingSummaryBody       `json:"listings"`
	Degraded       bool                             `json:"degraded"`
}

func (s *Server) interpretMarketplaceSearch(w http.ResponseWriter, r *http.Request) {
	body, err := decode[marketplaceSearchDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	result, err := s.search.Search(r.Context(), body.Query, body.Condition)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	response := marketplaceSearchBody{
		Interpretation: result.Interpretation,
		Listings:       make([]publicListingSummaryBody, 0, len(result.Listings)),
		Degraded:       result.Degraded,
	}
	for _, item := range result.Listings {
		response.Listings = append(response.Listings, publicListingSummaryFrom(item))
	}
	writeJSON(w, http.StatusOK, response)
}
