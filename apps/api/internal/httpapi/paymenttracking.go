package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/money"
	"github.com/prelovedpk/preloved/apps/api/internal/paymenttracking"
)

func (s *Server) fetchSellerPayments(w http.ResponseWriter, r *http.Request) {
	result, err := s.payments.SellerSummary(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, paymentSummaryFrom(result))
}

func (s *Server) requestSellerPayout(w http.ResponseWriter, r *http.Request) {
	body, err := decode[payoutRequestBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	result, err := s.payments.RequestPayout(r.Context(), userIDFrom(r.Context()), money.Paisa(body.AmountPaisa))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, payoutFrom(result))
}

func (s *Server) listMaintenancePayments(w http.ResponseWriter, r *http.Request) {
	result, err := s.payments.MaintenanceQueues(r.Context(), userIDFrom(r.Context()), r.URL.Query().Get("status"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	payouts := make([]maintenancePayoutBody, 0, len(result.Payouts))
	refunds := make([]refundBody, 0, len(result.Refunds))
	for _, item := range result.Payouts {
		payouts = append(payouts, maintenancePayoutFrom(item))
	}
	for _, item := range result.Refunds {
		refunds = append(refunds, refundFrom(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"payouts": payouts, "refunds": refunds})
}

func (s *Server) decideMaintenancePayout(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "payoutID"))
	if err != nil {
		s.fail(w, r, malformedID("payout_id"))
		return
	}
	body, err := decode[paymentDecisionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	result, err := s.payments.DecidePayout(r.Context(), userIDFrom(r.Context()), id, paymenttracking.Decision{Action: body.Action, ManualReference: body.ManualReference, Note: body.Note})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, maintenancePayoutFrom(result))
}

func (s *Server) decideMaintenanceRefund(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "refundID"))
	if err != nil {
		s.fail(w, r, malformedID("refund_id"))
		return
	}
	body, err := decode[paymentDecisionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	result, err := s.payments.DecideRefund(r.Context(), userIDFrom(r.Context()), id, paymenttracking.Decision{Action: body.Action, ManualReference: body.ManualReference, Note: body.Note})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, refundFrom(result))
}

type payoutRequestBody struct {
	AmountPaisa int64 `json:"amount_paisa"`
}
type paymentDecisionBody struct {
	Action          string `json:"action"`
	ManualReference string `json:"manual_reference"`
	Note            string `json:"note"`
}

// payoutBody is the seller's own view. It carries the masked destination only:
// the seller already knows where they told us to send the money, and echoing the
// full account number back on every read is a leak waiting for a shared screen.
type payoutBody struct {
	ID                  string  `json:"id"`
	SellerUserID        string  `json:"seller_user_id"`
	AmountPaisa         int64   `json:"amount_paisa"`
	Status              string  `json:"status"`
	ManualReference     string  `json:"manual_reference,omitempty"`
	Note                string  `json:"note,omitempty"`
	RequestedAt         string  `json:"requested_at"`
	ProcessedAt         *string `json:"processed_at"`
	DestinationKind     string  `json:"destination_kind"`
	DestinationBankName string  `json:"destination_bank_name,omitempty"`
	DestinationMasked   string  `json:"destination_masked_identifier"`
}

// maintenancePayoutBody is the operations view. It is the only representation
// that carries the full account identifier, because making the transfer by hand
// is impossible without it.
type maintenancePayoutBody struct {
	payoutBody
	DestinationAccountHolder string `json:"destination_account_holder"`
	DestinationIdentifier    string `json:"destination_account_identifier"`
}
type refundBody struct {
	ID              string  `json:"id"`
	OrderID         string  `json:"order_id"`
	BuyerUserID     string  `json:"buyer_user_id"`
	AmountPaisa     int64   `json:"amount_paisa"`
	Status          string  `json:"status"`
	ManualReference string  `json:"manual_reference,omitempty"`
	Note            string  `json:"note,omitempty"`
	RequestedAt     string  `json:"requested_at"`
	ProcessedAt     *string `json:"processed_at"`
}
type paymentSummaryBody struct {
	HeldPaisa      int64        `json:"held_paisa"`
	AvailablePaisa int64        `json:"available_paisa"`
	RequestedPaisa int64        `json:"requested_paisa"`
	PaidPaisa      int64        `json:"paid_paisa"`
	Payouts        []payoutBody `json:"payouts"`
}

func payoutFrom(item paymenttracking.Payout) payoutBody {
	return payoutBody{
		ID: item.ID.String(), SellerUserID: item.SellerUserID.String(), AmountPaisa: int64(item.Amount),
		Status: item.Status, ManualReference: item.ManualReference, Note: item.Note,
		RequestedAt: rfc3339(item.RequestedAt), ProcessedAt: optionalRFC3339(item.ProcessedAt),
		DestinationKind: item.Destination.Kind, DestinationBankName: item.Destination.BankName,
		DestinationMasked: item.Destination.MaskedIdentifier,
	}
}

func maintenancePayoutFrom(item paymenttracking.Payout) maintenancePayoutBody {
	return maintenancePayoutBody{
		payoutBody:               payoutFrom(item),
		DestinationAccountHolder: item.Destination.AccountHolderName,
		DestinationIdentifier:    item.Destination.AccountIdentifier,
	}
}
func refundFrom(item paymenttracking.Refund) refundBody {
	return refundBody{ID: item.ID.String(), OrderID: item.OrderID.String(), BuyerUserID: item.BuyerUserID.String(), AmountPaisa: int64(item.Amount), Status: item.Status, ManualReference: item.ManualReference, Note: item.Note, RequestedAt: rfc3339(item.RequestedAt), ProcessedAt: optionalRFC3339(item.ProcessedAt)}
}
func paymentSummaryFrom(item paymenttracking.Summary) paymentSummaryBody {
	payouts := make([]payoutBody, 0, len(item.Payouts))
	for _, payout := range item.Payouts {
		payouts = append(payouts, payoutFrom(payout))
	}
	return paymentSummaryBody{HeldPaisa: int64(item.Held), AvailablePaisa: int64(item.Available), RequestedPaisa: int64(item.Requested), PaidPaisa: int64(item.Paid), Payouts: payouts}
}
