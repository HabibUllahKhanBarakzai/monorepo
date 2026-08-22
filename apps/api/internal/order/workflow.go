package order

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/money"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

func (s *Service) PlanFulfilment(ctx context.Context, sellerUserID, orderID uuid.UUID, input FulfilmentPlan) (Item, error) {
	plan, err := normalizeFulfilment(input)
	if err != nil {
		return Item{}, err
	}
	err = s.db.Write(ctx, func(q *store.Queries) error {
		row, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if fetchErr != nil || row.SellerUserID != sellerUserID {
			return ErrNotFound
		}
		if row.Status != string(StatusPaid) && row.Status != string(StatusCODConfirmed) && row.Status != string(StatusFulfilmentPlanned) {
			return ErrActionNotAllowed
		}
		fulfilment, existingErr := q.FetchOrderFulfilment(ctx, orderID)
		if existingErr != nil && !pg.IsNotFound(existingErr) {
			return existingErr
		}
		if pg.IsNotFound(existingErr) {
			fulfilment.HandoverReference, fulfilment.DeliveryCode = references(orderID)
		}
		_, fetchErr = q.UpsertOrderFulfilment(ctx, store.UpsertOrderFulfilmentParams{
			OrderID: orderID, Method: string(plan.Method), Carrier: nullable(plan.Carrier),
			TrackingNumber: nullable(plan.TrackingNumber), PickupWindow: nullable(plan.PickupWindow),
			HandoverReference: fulfilment.HandoverReference, DeliveryCode: fulfilment.DeliveryCode,
		})
		if fetchErr != nil {
			return fetchErr
		}
		if row.Status == string(StatusFulfilmentPlanned) {
			return nil
		}
		from := Status(row.Status)
		return transition(ctx, q, row.ID, from, StatusFulfilmentPlanned, "seller", nil)
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchSeller(ctx, sellerUserID, orderID)
}

func (s *Service) DispatchSelfShip(ctx context.Context, sellerUserID, orderID uuid.UUID) (Item, error) {
	err := s.db.Write(ctx, func(q *store.Queries) error {
		row, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if fetchErr != nil || row.SellerUserID != sellerUserID {
			return ErrNotFound
		}
		if row.Status != string(StatusFulfilmentPlanned) {
			return ErrActionNotAllowed
		}
		fulfilment, fetchErr := q.FetchOrderFulfilment(ctx, orderID)
		if fetchErr != nil || fulfilment.Method != string(FulfilmentSelfShip) {
			return ErrActionNotAllowed
		}
		now := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		if fetchErr = q.MarkFulfilmentDispatched(ctx, store.MarkFulfilmentDispatchedParams{DispatchedAt: now, OrderID: orderID}); fetchErr != nil {
			return fetchErr
		}
		return transition(ctx, q, orderID, StatusFulfilmentPlanned, StatusInTransit, "seller", fulfilment.TrackingNumber)
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchSeller(ctx, sellerUserID, orderID)
}

func (s *Service) AcceptDelivery(ctx context.Context, buyerUserID, orderID uuid.UUID) (Item, error) {
	err := s.db.Write(ctx, func(q *store.Queries) error {
		row, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if fetchErr != nil || row.BuyerUserID != buyerUserID {
			return ErrNotFound
		}
		if err := transition(ctx, q, orderID, StatusDelivered, StatusCompleted, "buyer", nil); err != nil {
			return err
		}
		return q.ReleaseSellerEarning(ctx, store.ReleaseSellerEarningParams{AvailableAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, OrderID: orderID})
	})
	if err != nil {
		return Item{}, err
	}
	return s.Fetch(ctx, buyerUserID, orderID)
}

func (s *Service) OpenDispute(ctx context.Context, buyerUserID, orderID uuid.UUID, input DisputeInput) (Item, error) {
	dispute, err := normalizeDispute(input)
	if err != nil {
		return Item{}, err
	}
	err = s.db.Write(ctx, func(q *store.Queries) error {
		row, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if fetchErr != nil || row.BuyerUserID != buyerUserID {
			return ErrNotFound
		}
		if row.Status != string(StatusDelivered) {
			return ErrActionNotAllowed
		}
		fulfilment, fetchErr := q.FetchOrderFulfilment(ctx, orderID)
		if fetchErr != nil || !fulfilment.InspectionExpiresAt.Valid || !s.clock.Now().Before(fulfilment.InspectionExpiresAt.Time) {
			return ErrActionNotAllowed
		}
		if _, fetchErr = q.InsertOrderDispute(ctx, store.InsertOrderDisputeParams{OrderID: orderID, OpenedByUserID: buyerUserID, Reason: string(dispute.Reason), Explanation: dispute.Explanation}); fetchErr != nil {
			return fetchErr
		}
		return transition(ctx, q, orderID, StatusDelivered, StatusDisputed, "buyer", nil)
	})
	if err != nil {
		return Item{}, err
	}
	return s.Fetch(ctx, buyerUserID, orderID)
}

func (s *Service) WithdrawDispute(ctx context.Context, buyerUserID, orderID uuid.UUID) (Item, error) {
	err := s.db.Write(ctx, func(q *store.Queries) error {
		row, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if fetchErr != nil || row.BuyerUserID != buyerUserID {
			return ErrNotFound
		}
		if _, fetchErr = q.WithdrawOrderDispute(ctx, store.WithdrawOrderDisputeParams{ResolvedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, OrderID: orderID, OpenedByUserID: buyerUserID}); pg.IsNotFound(fetchErr) {
			return ErrActionNotAllowed
		}
		if fetchErr != nil {
			return fetchErr
		}
		return transition(ctx, q, orderID, StatusDisputed, StatusDelivered, "buyer", nil)
	})
	if err != nil {
		return Item{}, err
	}
	return s.Fetch(ctx, buyerUserID, orderID)
}

func (s *Service) MaintenanceTransit(ctx context.Context, actorUserID, orderID uuid.UUID) (Item, error) {
	return s.maintenanceTransition(ctx, actorUserID, orderID, StatusFulfilmentPlanned, StatusInTransit, false, "operations")
}

func (s *Service) MaintenanceDelivered(ctx context.Context, actorUserID, orderID uuid.UUID) (Item, error) {
	return s.maintenanceTransition(ctx, actorUserID, orderID, StatusInTransit, StatusDelivered, true, "courier_event")
}

func (s *Service) RecordCODCollection(ctx context.Context, actorUserID, orderID uuid.UUID, reference string) (Item, error) {
	reference = strings.Join(strings.Fields(reference), " ")
	if len(reference) < 3 || len(reference) > 120 {
		return Item{}, validation.Invalid{Problems: []validation.Problem{{Field: "collection_reference", Code: "length", Message: "Enter the courier collection reference."}}}
	}
	err := s.db.Write(ctx, func(q *store.Queries) error {
		if err := s.requireAdmin(ctx, q, actorUserID); err != nil {
			return err
		}
		row, err := q.FetchOrderForUpdate(ctx, orderID)
		if pg.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.Status != string(StatusInTransit) || row.PaymentMethod != string(PaymentCOD) {
			return ErrActionNotAllowed
		}
		now := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		if _, err = q.RecordCODCollection(ctx, store.RecordCODCollectionParams{CollectionReference: &reference, CollectedAt: now, OrderID: orderID}); pg.IsNotFound(err) {
			return ErrActionNotAllowed
		} else if err != nil {
			return err
		}
		return q.InsertHeldSellerEarning(ctx, store.InsertHeldSellerEarningParams{OrderID: row.ID, SellerUserID: row.SellerUserID, AmountPaisa: row.ItemPricePaisa})
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchMaintenance(ctx, actorUserID, orderID)
}

func (s *Service) RecordCODReturn(ctx context.Context, actorUserID, orderID uuid.UUID, reason string) (Item, error) {
	reason = strings.Join(strings.Fields(reason), " ")
	if len(reason) < 10 || len(reason) > 500 {
		return Item{}, validation.Invalid{Problems: []validation.Problem{{Field: "return_reason", Code: "length", Message: "Record the return reason in 10 to 500 characters."}}}
	}
	err := s.db.Write(ctx, func(q *store.Queries) error {
		if err := s.requireAdmin(ctx, q, actorUserID); err != nil {
			return err
		}
		row, err := q.FetchOrderForUpdate(ctx, orderID)
		if pg.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.Status != string(StatusInTransit) || row.PaymentMethod != string(PaymentCOD) {
			return ErrActionNotAllowed
		}
		now := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		if _, err = q.RecordCODReturn(ctx, store.RecordCODReturnParams{ReturnReason: &reason, ReturnedAt: now, OrderID: orderID}); pg.IsNotFound(err) {
			return ErrActionNotAllowed
		} else if err != nil {
			return err
		}
		if _, err = q.RestoreCapturedInventory(ctx, store.RestoreCapturedInventoryParams{ListingID: row.ListingID, VariantID: row.VariantID}); err != nil {
			return err
		}
		return transition(ctx, q, orderID, StatusInTransit, StatusReturned, "operations_rto", nil)
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchMaintenance(ctx, actorUserID, orderID)
}

func (s *Service) ResolveDispute(ctx context.Context, actorUserID, orderID uuid.UUID, resolution Resolution, note string) (Item, error) {
	note = strings.Join(strings.Fields(note), " ")
	if len(note) < 10 || len(note) > 1000 {
		return Item{}, validation.Invalid{Problems: []validation.Problem{{Field: "note", Code: "length", Message: "Explain the decision in 10 to 1,000 characters."}}}
	}
	var to Status
	var disputeStatus DisputeStatus
	var refundNotice notification.Item
	switch resolution {
	case ResolutionRefund:
		to, disputeStatus = StatusRefundPending, DisputeResolvedRefund
	case ResolutionRelease:
		to, disputeStatus = StatusCompleted, DisputeResolvedRelease
	default:
		return Item{}, ErrActionNotAllowed
	}
	err := s.db.Write(ctx, func(q *store.Queries) error {
		if err := s.requireAdmin(ctx, q, actorUserID); err != nil {
			return err
		}
		row, fetchErr := q.FetchOrderForUpdate(ctx, orderID)
		if fetchErr != nil {
			return ErrNotFound
		}
		if row.Status != string(StatusDisputed) {
			return ErrActionNotAllowed
		}
		if _, fetchErr = q.ResolveOrderDispute(ctx, store.ResolveOrderDisputeParams{Status: string(disputeStatus), ResolutionNote: &note, ResolvedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, OrderID: orderID}); fetchErr != nil {
			return fetchErr
		}
		if resolution == ResolutionRefund {
			if fetchErr = q.InsertBuyerRefund(ctx, store.InsertBuyerRefundParams{OrderID: row.ID, BuyerUserID: row.BuyerUserID, AmountPaisa: row.TotalPaisa}); fetchErr != nil {
				return fetchErr
			}
			if fetchErr = q.RefundSellerEarning(ctx, row.ID); fetchErr != nil {
				return fetchErr
			}
			refund, fetchErr := q.FetchBuyerRefundByOrder(ctx, row.ID)
			if fetchErr != nil {
				return fetchErr
			}
			refundNotice, fetchErr = s.notifications.CreateWithin(ctx, q, notification.Draft{RecipientUserID: row.BuyerUserID, Kind: notification.KindRefundPending,
				Title: "Refund approved", Body: "Operations approved your refund. It will be marked complete after the manual transfer is recorded.",
				ResourceKind: notification.ResourceRefund, ResourceID: refund.ID, Destination: "/purchases/" + row.ID.String(), DedupeKey: "refund:" + refund.ID.String() + ":pending"})
			if fetchErr != nil {
				return fetchErr
			}
		} else if fetchErr = q.ReleaseSellerEarning(ctx, store.ReleaseSellerEarningParams{AvailableAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, OrderID: row.ID}); fetchErr != nil {
			return fetchErr
		}
		return transition(ctx, q, orderID, StatusDisputed, to, "operations", nil)
	})
	if err != nil {
		return Item{}, err
	}
	if refundNotice.ID != uuid.Nil {
		s.notifications.Publish(refundNotice)
	}
	return s.FetchMaintenance(ctx, actorUserID, orderID)
}

func (s *Service) maintenanceTransition(ctx context.Context, actorUserID, orderID uuid.UUID, from, to Status, delivered bool, source string) (Item, error) {
	err := s.db.Write(ctx, func(q *store.Queries) error {
		if err := s.requireAdmin(ctx, q, actorUserID); err != nil {
			return err
		}
		if _, err := q.FetchOrderFulfilment(ctx, orderID); err != nil {
			return ErrActionNotAllowed
		}
		if delivered {
			row, err := q.FetchOrderForUpdate(ctx, orderID)
			if err != nil {
				return err
			}
			if row.PaymentMethod == string(PaymentCOD) {
				cod, err := q.FetchCODRecord(ctx, orderID)
				if err != nil || cod.Status != "collected" {
					return ErrActionNotAllowed
				}
			}
		}
		now := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		if delivered {
			if err := q.MarkFulfilmentDelivered(ctx, store.MarkFulfilmentDeliveredParams{DeliveredAt: now, InspectionExpiresAt: pgtype.Timestamptz{Time: s.clock.Now().Add(InspectionWindow), Valid: true}, OrderID: orderID}); err != nil {
				return err
			}
		} else if err := q.MarkFulfilmentDispatched(ctx, store.MarkFulfilmentDispatchedParams{DispatchedAt: now, OrderID: orderID}); err != nil {
			return err
		}
		return transition(ctx, q, orderID, from, to, source, nil)
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchMaintenance(ctx, actorUserID, orderID)
}

func transition(ctx context.Context, q *store.Queries, orderID uuid.UUID, from, to Status, source string, reference *string) error {
	if _, err := q.TransitionOrderStatus(ctx, store.TransitionOrderStatusParams{ID: orderID, FromStatus: string(from), ToStatus: string(to)}); pg.IsNotFound(err) {
		return ErrActionNotAllowed
	} else if err != nil {
		return err
	}
	fromValue := string(from)
	return q.InsertOrderStatusEvent(ctx, store.InsertOrderStatusEventParams{OrderID: orderID, FromStatus: &fromValue, ToStatus: string(to), Source: source, Reference: reference})
}

func (s *Service) requireAdmin(ctx context.Context, q *store.Queries, actorUserID uuid.UUID) error {
	allowed, err := q.UserIsAdmin(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func normalizeFulfilment(input FulfilmentPlan) (FulfilmentPlan, error) {
	input.Carrier = strings.Join(strings.Fields(input.Carrier), " ")
	input.TrackingNumber = strings.TrimSpace(input.TrackingNumber)
	input.PickupWindow = strings.Join(strings.Fields(input.PickupWindow), " ")
	if input.Method != FulfilmentDropoff && input.Method != FulfilmentCourierPickup && input.Method != FulfilmentSelfShip {
		return FulfilmentPlan{}, validation.Invalid{Problems: []validation.Problem{{Field: "method", Code: "unknown", Message: "Choose a handover method."}}}
	}
	if input.Method == FulfilmentSelfShip && (input.Carrier == "" || input.TrackingNumber == "") {
		return FulfilmentPlan{}, validation.Invalid{Problems: []validation.Problem{{Field: "tracking_number", Code: "required", Message: "Add the carrier and tracking number for self-shipping."}}}
	}
	if input.Method == FulfilmentCourierPickup && input.PickupWindow == "" {
		return FulfilmentPlan{}, validation.Invalid{Problems: []validation.Problem{{Field: "pickup_window", Code: "required", Message: "Choose a pickup window."}}}
	}
	return input, nil
}

func normalizeDispute(input DisputeInput) (DisputeInput, error) {
	input.Explanation = strings.Join(strings.Fields(input.Explanation), " ")
	known := input.Reason == DisputeNotAsDescribed || input.Reason == DisputeDamaged || input.Reason == DisputeMissingPieces || input.Reason == DisputeAuthenticity
	if !known {
		return DisputeInput{}, validation.Invalid{Problems: []validation.Problem{{Field: "reason", Code: "unknown", Message: "Choose what went wrong."}}}
	}
	if len(input.Explanation) < 10 || len(input.Explanation) > 1000 {
		return DisputeInput{}, validation.Invalid{Problems: []validation.Problem{{Field: "explanation", Code: "length", Message: "Explain the issue in 10 to 1,000 characters."}}}
	}
	return input, nil
}

func references(orderID uuid.UUID) (string, string) {
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		panic(fmt.Sprintf("order reference randomness: %v", err))
	}
	delivery, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		panic(fmt.Sprintf("delivery code randomness: %v", err))
	}
	return fmt.Sprintf("PL-%s-%04d", strings.ToUpper(orderID.String()[:8]), n.Int64()), fmt.Sprintf("%04d", delivery.Int64())
}

func (s *Service) items(ctx context.Context, rows []store.Order, queryErr error) ([]Item, error) {
	if queryErr != nil {
		return nil, queryErr
	}
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		attempt, err := s.db.Read().FetchLatestPaymentAttempt(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		item, err := s.enrich(ctx, itemFrom(row, attempt))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) enrich(ctx context.Context, item Item) (Item, error) {
	cod, err := s.db.Read().FetchCODRecord(ctx, item.ID)
	if err == nil {
		item.COD = &COD{
			Advance: money.Paisa(cod.AdvancePaisa), AmountDue: money.Paisa(cod.AmountDuePaisa),
			BuyerTrustCeiling: money.Paisa(cod.BuyerTrustCeilingPaisa), SellerCeiling: money.Paisa(cod.SellerCeilingPaisa),
			Status: cod.Status, CollectionReference: value(cod.CollectionReference),
			ConfirmedAt: optionalTime(cod.ConfirmedAt), CollectedAt: optionalTime(cod.CollectedAt),
			ReturnedAt: optionalTime(cod.ReturnedAt), ReturnReason: value(cod.ReturnReason),
		}
	} else if !pg.IsNotFound(err) {
		return Item{}, err
	}
	fulfilment, err := s.db.Read().FetchOrderFulfilment(ctx, item.ID)
	if err == nil {
		item.Fulfilment = fulfilmentFrom(fulfilment)
	} else if !pg.IsNotFound(err) {
		return Item{}, err
	}
	dispute, err := s.db.Read().FetchOrderDispute(ctx, item.ID)
	if err == nil {
		item.Dispute = disputeFrom(dispute)
	} else if !pg.IsNotFound(err) {
		return Item{}, err
	}
	refund, err := s.db.Read().FetchBuyerRefundByOrder(ctx, item.ID)
	if err == nil {
		item.Refund = &Refund{ID: refund.ID, Amount: money.Paisa(refund.AmountPaisa), Status: refund.Status,
			ManualReference: value(refund.ManualReference), Note: value(refund.Note), RequestedAt: refund.RequestedAt.Time,
			ProcessedAt: optionalTime(refund.ProcessedAt)}
	} else if !pg.IsNotFound(err) {
		return Item{}, err
	}
	reviewRow, err := s.db.Read().FetchOrderReview(ctx, item.ID)
	if err == nil {
		item.Review = &Review{ID: reviewRow.ID, Rating: reviewRow.Rating, Comment: value(reviewRow.Comment), Anonymous: reviewRow.Anonymous, Status: reviewRow.Status, CreatedAt: reviewRow.CreatedAt.Time}
	} else if !pg.IsNotFound(err) {
		return Item{}, err
	}
	item.CanReview = item.Status == StatusCompleted && item.Review == nil
	events, err := s.db.Read().ListOrderStatusEvents(ctx, item.ID)
	if err != nil {
		return Item{}, err
	}
	for _, event := range events {
		var from *Status
		if event.FromStatus != nil {
			value := Status(*event.FromStatus)
			from = &value
		}
		item.Events = append(item.Events, StatusEvent{From: from, To: Status(event.ToStatus), Source: event.Source, Reference: value(event.Reference), CreatedAt: event.CreatedAt.Time})
	}
	return item, nil
}

func fulfilmentFrom(row store.OrderFulfilment) *Fulfilment {
	return &Fulfilment{Method: FulfilmentMethod(row.Method), Carrier: value(row.Carrier), TrackingNumber: value(row.TrackingNumber), PickupWindow: value(row.PickupWindow), HandoverReference: row.HandoverReference, DeliveryCode: row.DeliveryCode, PlannedAt: row.PlannedAt.Time, DispatchedAt: optionalTime(row.DispatchedAt), DeliveredAt: optionalTime(row.DeliveredAt), InspectionExpiresAt: optionalTime(row.InspectionExpiresAt)}
}

func disputeFrom(row store.OrderDispute) *Dispute {
	return &Dispute{ID: row.ID, Reason: DisputeReason(row.Reason), Explanation: row.Explanation, Status: DisputeStatus(row.Status), ResolutionNote: value(row.ResolutionNote), OpenedAt: row.OpenedAt.Time, ResolvedAt: optionalTime(row.ResolvedAt)}
}

func optionalTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}
