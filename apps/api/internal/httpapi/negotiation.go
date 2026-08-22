package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/negotiation"
)

func (s *Server) createNegotiation(w http.ResponseWriter, r *http.Request) {
	body, err := decode[negotiationStartBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	listingID, err := uuid.Parse(body.ListingID)
	if err != nil {
		s.fail(w, r, malformedID("listing_id"))
		return
	}
	created, err := s.offers.Start(r.Context(), userIDFrom(r.Context()), negotiation.StartInput{
		ListingID: listingID, AmountPKR: body.AmountPKR,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, negotiationFrom(created))
}

func (s *Server) listBuyerNegotiations(w http.ResponseWriter, r *http.Request) {
	items, err := s.offers.ListBuyer(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"negotiations": negotiationCollection(items)})
}

func (s *Server) listSellerNegotiations(w http.ResponseWriter, r *http.Request) {
	items, err := s.offers.ListSeller(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"negotiations": negotiationCollection(items)})
}

func (s *Server) fetchBuyerNegotiation(w http.ResponseWriter, r *http.Request) {
	id, err := parseNegotiationID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.offers.FetchBuyer(r.Context(), userIDFrom(r.Context()), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, negotiationFrom(item))
}

func (s *Server) fetchSellerNegotiation(w http.ResponseWriter, r *http.Request) {
	id, err := parseNegotiationID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.offers.FetchSeller(r.Context(), userIDFrom(r.Context()), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, negotiationFrom(item))
}

func (s *Server) actOnBuyerNegotiation(w http.ResponseWriter, r *http.Request) {
	s.actOnNegotiation(w, r, true)
}

func (s *Server) actOnSellerNegotiation(w http.ResponseWriter, r *http.Request) {
	s.actOnNegotiation(w, r, false)
}

func (s *Server) actOnNegotiation(w http.ResponseWriter, r *http.Request, buyer bool) {
	id, err := parseNegotiationID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body, err := decode[negotiationActionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	expectedID, err := uuid.Parse(body.ExpectedOfferID)
	if err != nil {
		s.fail(w, r, malformedID("expected_offer_id"))
		return
	}
	input := negotiation.ActionInput{
		Action: negotiation.Action(body.Action), ExpectedOfferID: expectedID, AmountPKR: body.AmountPKR,
	}
	var item negotiation.Thread
	if buyer {
		item, err = s.offers.ActBuyer(r.Context(), userIDFrom(r.Context()), id, input)
	} else {
		item, err = s.offers.ActSeller(r.Context(), userIDFrom(r.Context()), id, input)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, negotiationFrom(item))
}

func parseNegotiationID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "negotiationID"))
	if err != nil {
		return uuid.Nil, malformedID("negotiation_id")
	}
	return id, nil
}

func negotiationCollection(items []negotiation.Thread) []negotiationBody {
	body := make([]negotiationBody, 0, len(items))
	for _, item := range items {
		body = append(body, negotiationFrom(item))
	}
	return body
}
