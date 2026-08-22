package httpapi

import (
	"net/http"

	"github.com/prelovedpk/preloved/apps/api/internal/payoutdestination"
)

func (s *Server) fetchPayoutReadiness(w http.ResponseWriter, r *http.Request) {
	readiness, err := s.payoutDestinations.Readiness(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, payoutReadinessFrom(readiness))
}

// fetchPayoutDestination returns the owner their own full identifier. Nobody
// else has a route to it: operations reads the snapshot on a payout instead.
func (s *Server) fetchPayoutDestination(w http.ResponseWriter, r *http.Request) {
	destination, err := s.payoutDestinations.Fetch(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, payoutDestinationFrom(destination))
}

func (s *Server) setPayoutDestination(w http.ResponseWriter, r *http.Request) {
	body, err := decode[payoutDestinationRequestBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	saved, err := s.payoutDestinations.Set(r.Context(), userIDFrom(r.Context()), payoutdestination.Draft{
		Kind: body.Kind, AccountHolderName: body.AccountHolderName,
		AccountIdentifier: body.AccountIdentifier, BankName: body.BankName,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, maskedDestinationFrom(&saved))
}

// --- wire types ---------------------------------------------------------------------

type payoutDestinationRequestBody struct {
	Kind              string `json:"kind"`
	AccountHolderName string `json:"account_holder_name"`
	AccountIdentifier string `json:"account_identifier"`
	BankName          string `json:"bank_name"`
}

type maskedDestinationBody struct {
	Kind              string `json:"kind"`
	AccountHolderName string `json:"account_holder_name"`
	BankName          string `json:"bank_name,omitempty"`
	MaskedIdentifier  string `json:"masked_identifier"`
	UpdatedAt         string `json:"updated_at"`
}

type payoutDestinationBody struct {
	maskedDestinationBody
	AccountIdentifier string `json:"account_identifier"`
}

type payoutReadinessBody struct {
	PhoneVerified     bool                   `json:"phone_verified"`
	PayoutDestination *maskedDestinationBody `json:"payout_destination"`
	CodEligible       bool                   `json:"cod_eligible"`
	Blockers          []string               `json:"blockers"`
	CanRequestPayout  bool                   `json:"can_request_payout"`
}

func maskedDestinationFrom(item *payoutdestination.Masked) *maskedDestinationBody {
	if item == nil {
		return nil
	}
	return &maskedDestinationBody{
		Kind: string(item.Kind), AccountHolderName: item.AccountHolderName,
		BankName: item.BankName, MaskedIdentifier: item.MaskedIdentifier,
		UpdatedAt: rfc3339(item.UpdatedAt),
	}
}

func payoutDestinationFrom(item payoutdestination.Destination) payoutDestinationBody {
	masked := item.Masked()
	return payoutDestinationBody{
		maskedDestinationBody: *maskedDestinationFrom(&masked),
		AccountIdentifier:     item.AccountIdentifier,
	}
}

func payoutReadinessFrom(item payoutdestination.Readiness) payoutReadinessBody {
	blockers := item.Blockers
	if blockers == nil {
		blockers = []string{}
	}
	return payoutReadinessBody{
		PhoneVerified:     item.PhoneVerified,
		PayoutDestination: maskedDestinationFrom(item.Destination),
		CodEligible:       item.CodEligible,
		Blockers:          blockers,
		CanRequestPayout:  !item.PayoutBlocked(),
	}
}
