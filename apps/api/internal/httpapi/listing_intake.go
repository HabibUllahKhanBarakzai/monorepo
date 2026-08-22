package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/listingintake"
)

func (s *Server) createListingIntakeSession(w http.ResponseWriter, r *http.Request) {
	body, err := decode[listingIntakeSessionDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	categoryID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		s.fail(w, r, malformedID("category_id"))
		return
	}
	session, err := s.intake.CreateSession(r.Context(), userIDFrom(r.Context()), categoryID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, listingIntakeSessionFrom(session))
}

func (s *Server) fetchListingIntakeSession(w http.ResponseWriter, r *http.Request) {
	sessionID, ok := parseListingIntakeSessionID(w, r, s)
	if !ok {
		return
	}
	session, err := s.intake.FetchSession(r.Context(), userIDFrom(r.Context()), sessionID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingIntakeSessionFrom(session))
}

func (s *Server) createListingIntakeTurn(w http.ResponseWriter, r *http.Request) {
	sessionID, ok := parseListingIntakeSessionID(w, r, s)
	if !ok {
		return
	}
	body, err := decode[listingIntakeTurnDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	messageID, err := uuid.Parse(body.MessageID)
	if err != nil {
		s.fail(w, r, malformedID("message_id"))
		return
	}
	mediaIDs := make([]uuid.UUID, 0, len(body.MediaIDs))
	for _, raw := range body.MediaIDs {
		id, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			s.fail(w, r, malformedID("media_ids"))
			return
		}
		mediaIDs = append(mediaIDs, id)
	}
	var text *string
	if body.Text != nil {
		trimmed := strings.TrimSpace(*body.Text)
		text = &trimmed
	}
	result, err := s.intake.ProcessTurn(r.Context(), userIDFrom(r.Context()), sessionID, listingintake.TurnInput{
		TurnSeq: body.TurnSeq, MessageID: messageID, Text: text,
		MediaIDs: mediaIDs, ConfirmFields: body.ConfirmFields,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingIntakeTurnFrom(result))
}

func parseListingIntakeSessionID(w http.ResponseWriter, r *http.Request, s *Server) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "sessionID"))
	if err != nil {
		s.fail(w, r, malformedID("session_id"))
		return uuid.Nil, false
	}
	return id, true
}
