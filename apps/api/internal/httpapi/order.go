package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/config"
	"github.com/prelovedpk/preloved/apps/api/internal/order"
)

func (s *Server) fetchCODOption(w http.ResponseWriter, r *http.Request) {
	listingID, err := uuid.Parse(r.URL.Query().Get("listing_id"))
	if err != nil {
		s.fail(w, r, malformedID("listing_id"))
		return
	}
	var acceptedOfferID *uuid.UUID
	if raw := r.URL.Query().Get("accepted_offer_id"); raw != "" {
		parsed, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			s.fail(w, r, malformedID("accepted_offer_id"))
			return
		}
		acceptedOfferID = &parsed
	}
	option, err := s.orders.CODOptions(r.Context(), userIDFrom(r.Context()), listingID, acceptedOfferID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, codOptionFrom(option))
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	body, err := decode[orderDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	listingID, err := uuid.Parse(body.ListingID)
	if err != nil {
		s.fail(w, r, malformedID("listing_id"))
		return
	}
	idempotencyKey, err := uuid.Parse(body.IdempotencyKey)
	if err != nil {
		s.fail(w, r, malformedID("idempotency_key"))
		return
	}
	var acceptedOfferID *uuid.UUID
	if body.AcceptedOfferID != "" {
		parsed, parseErr := uuid.Parse(body.AcceptedOfferID)
		if parseErr != nil {
			s.fail(w, r, malformedID("accepted_offer_id"))
			return
		}
		acceptedOfferID = &parsed
	}
	created, err := s.orders.Start(r.Context(), userIDFrom(r.Context()), order.Draft{
		ListingID: listingID, AcceptedOfferID: acceptedOfferID, IdempotencyKey: idempotencyKey,
		PaymentMethod:  order.PaymentMethod(body.PaymentMethod),
		DeliveryMethod: order.DeliveryMethod(body.DeliveryMethod),
		Address: order.Address{
			FirstName: body.Address.FirstName, LastName: body.Address.LastName,
			Line: body.Address.Line, City: body.Address.City,
			Landmark: body.Address.Landmark, Phone: body.Address.Phone,
		},
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, orderFrom(created))
}

func (s *Server) fetchOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "orderID"))
	if err != nil {
		s.fail(w, r, malformedID("order_id"))
		return
	}
	item, err := s.orders.Fetch(r.Context(), userIDFrom(r.Context()), orderID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orderFrom(item))
}

func (s *Server) listBuyerOrders(w http.ResponseWriter, r *http.Request) {
	items, err := s.orders.ListBuyer(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]orderBody, 0, len(items))
	for _, item := range items {
		body = append(body, orderFrom(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": body})
}

func (s *Server) listSellerOrders(w http.ResponseWriter, r *http.Request) {
	items, err := s.orders.ListSeller(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]orderBody, 0, len(items))
	for _, item := range items {
		body = append(body, sellerOrderFrom(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": body})
}

func (s *Server) fetchSellerOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseOrderID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.orders.FetchSeller(r.Context(), userIDFrom(r.Context()), orderID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sellerOrderFrom(item))
}

func (s *Server) actOnBuyerOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseOrderID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body, err := decode[orderActionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var item order.Item
	switch body.Action {
	case "accept_delivery":
		item, err = s.orders.AcceptDelivery(r.Context(), userIDFrom(r.Context()), orderID)
	case "open_dispute":
		item, err = s.orders.OpenDispute(r.Context(), userIDFrom(r.Context()), orderID, order.DisputeInput{Reason: order.DisputeReason(body.Reason), Explanation: body.Explanation})
	case "withdraw_dispute":
		item, err = s.orders.WithdrawDispute(r.Context(), userIDFrom(r.Context()), orderID)
	default:
		err = order.ErrActionNotAllowed
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orderFrom(item))
}

func (s *Server) actOnSellerOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseOrderID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body, err := decode[orderActionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var item order.Item
	switch body.Action {
	case "plan_fulfilment":
		item, err = s.orders.PlanFulfilment(r.Context(), userIDFrom(r.Context()), orderID, order.FulfilmentPlan{Method: order.FulfilmentMethod(body.Method), Carrier: body.Carrier, TrackingNumber: body.TrackingNumber, PickupWindow: body.PickupWindow})
	case "dispatch_self_ship":
		item, err = s.orders.DispatchSelfShip(r.Context(), userIDFrom(r.Context()), orderID)
	default:
		err = order.ErrActionNotAllowed
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sellerOrderFrom(item))
}

func (s *Server) listMaintenanceOrders(w http.ResponseWriter, r *http.Request) {
	items, err := s.orders.ListMaintenance(r.Context(), userIDFrom(r.Context()), order.Status(r.URL.Query().Get("status")))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]orderBody, 0, len(items))
	for _, item := range items {
		body = append(body, orderFrom(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": body})
}

func (s *Server) fetchMaintenanceOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseOrderID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.orders.FetchMaintenance(r.Context(), userIDFrom(r.Context()), orderID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orderFrom(item))
}

func (s *Server) actOnMaintenanceOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseOrderID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body, err := decode[orderActionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var item order.Item
	switch body.Action {
	case "mark_in_transit":
		item, err = s.orders.MaintenanceTransit(r.Context(), userIDFrom(r.Context()), orderID)
	case "mark_delivered":
		item, err = s.orders.MaintenanceDelivered(r.Context(), userIDFrom(r.Context()), orderID)
	case "record_cod_collection":
		item, err = s.orders.RecordCODCollection(r.Context(), userIDFrom(r.Context()), orderID, body.CollectionReference)
	case "mark_returned":
		item, err = s.orders.RecordCODReturn(r.Context(), userIDFrom(r.Context()), orderID, body.ReturnReason)
	case "resolve_dispute":
		item, err = s.orders.ResolveDispute(r.Context(), userIDFrom(r.Context()), orderID, order.Resolution(body.Resolution), body.Note)
	default:
		err = order.ErrActionNotAllowed
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orderFrom(item))
}

func parseOrderID(r *http.Request) (uuid.UUID, error) {
	value, err := uuid.Parse(chi.URLParam(r, "orderID"))
	if err != nil {
		return uuid.Nil, malformedID("order_id")
	}
	return value, nil
}

func (s *Server) confirmDemoPayment(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Environment != config.Development {
		writeProblem(w, problem{Type: "https://preloved.pk/problems/not-found", Title: "Not found", Status: http.StatusNotFound})
		return
	}
	body, err := decode[demoPaymentConfirmationBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	attemptID, err := uuid.Parse(body.AttemptID)
	if err != nil {
		s.fail(w, r, malformedID("attempt_id"))
		return
	}
	item, err := s.orders.ConfirmDemoPayment(r.Context(), attemptID, body.Token)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, orderFrom(item))
}
