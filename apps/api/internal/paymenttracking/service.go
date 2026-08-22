package paymenttracking

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/money"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

type Service struct {
	db            *pg.DB
	clock         clock.Clock
	notifications *notification.Service
}

func NewService(db *pg.DB, currentClock clock.Clock, notifications *notification.Service) *Service {
	return &Service{db: db, clock: currentClock, notifications: notifications}
}

func (s *Service) SellerSummary(ctx context.Context, sellerUserID uuid.UUID) (Summary, error) {
	if _, err := s.db.Read().FetchSellerPaymentIdentity(ctx, sellerUserID); err != nil {
		if pg.IsNotFound(err) {
			return Summary{}, ErrNotSeller
		}
		return Summary{}, err
	}
	row, err := s.db.Read().FetchSellerPaymentSummary(ctx, sellerUserID)
	if err != nil {
		return Summary{}, err
	}
	rows, err := s.db.Read().ListSellerPayouts(ctx, sellerUserID)
	if err != nil {
		return Summary{}, err
	}
	result := Summary{Held: money.Paisa(row.HeldPaisa), Available: money.Paisa(row.AvailablePaisa), Requested: money.Paisa(row.RequestedPaisa), Paid: money.Paisa(row.PaidPaisa), Payouts: make([]Payout, 0, len(rows))}
	for _, item := range rows {
		result.Payouts = append(result.Payouts, payoutFrom(item))
	}
	return result, nil
}

func (s *Service) RequestPayout(ctx context.Context, sellerUserID uuid.UUID, amount money.Paisa) (Payout, error) {
	if amount <= 0 {
		return Payout{}, invalid("amount_paisa", "Enter an amount greater than zero.")
	}
	var created store.SellerPayout
	err := s.db.Write(ctx, func(q *store.Queries) error {
		if _, err := q.LockSellerPayments(ctx, sellerUserID); err != nil {
			if pg.IsNotFound(err) {
				return ErrNotSeller
			}
			return err
		}
		gate, err := q.FetchSellerPayoutGate(ctx, sellerUserID)
		if err != nil {
			return err
		}
		// Checked before the balance, because "we do not know where to send it"
		// is a truer answer than "that amount is not available".
		if gate.DestinationKind == nil {
			return ErrPayoutDestinationMissing
		}
		summary, err := q.FetchSellerPaymentSummary(ctx, sellerUserID)
		if err != nil {
			return err
		}
		if int64(amount) > summary.AvailablePaisa {
			return ErrInsufficientEarnings
		}
		created, err = q.InsertSellerPayout(ctx, store.InsertSellerPayoutParams{
			SellerUserID: sellerUserID, AmountPaisa: int64(amount),
			DestinationKind:              *gate.DestinationKind,
			DestinationAccountHolder:     value(gate.DestinationAccountHolder),
			DestinationAccountIdentifier: value(gate.DestinationAccountIdentifier),
			DestinationBankName:          gate.DestinationBankName,
			DestinationMaskedIdentifier:  value(gate.DestinationMaskedIdentifier),
		})
		return err
	})
	if err != nil {
		return Payout{}, err
	}
	return payoutFrom(created), nil
}

func (s *Service) MaintenanceQueues(ctx context.Context, actor uuid.UUID, status string) (Queues, error) {
	if err := requireAdmin(ctx, s.db.Read(), actor); err != nil {
		return Queues{}, err
	}
	payouts, err := s.db.Read().ListMaintenancePayouts(ctx, status)
	if err != nil {
		return Queues{}, err
	}
	refunds, err := s.db.Read().ListMaintenanceRefunds(ctx, status)
	if err != nil {
		return Queues{}, err
	}
	result := Queues{Payouts: make([]Payout, 0, len(payouts)), Refunds: make([]Refund, 0, len(refunds))}
	for _, item := range payouts {
		result.Payouts = append(result.Payouts, payoutFrom(item))
	}
	for _, item := range refunds {
		result.Refunds = append(result.Refunds, refundFrom(item))
	}
	return result, nil
}

func (s *Service) DecidePayout(ctx context.Context, actor, payoutID uuid.UUID, input Decision) (Payout, error) {
	input, err := normalizeDecision(input)
	if err != nil {
		return Payout{}, err
	}
	var updated store.SellerPayout
	var notice notification.Item
	err = s.db.Write(ctx, func(q *store.Queries) error {
		if err := requireAdmin(ctx, q, actor); err != nil {
			return err
		}
		if _, err := q.FetchSellerPayoutForUpdate(ctx, payoutID); err != nil {
			if pg.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		now := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		var updateErr error
		if input.Action == "mark_paid" {
			updated, updateErr = q.MarkSellerPayoutPaid(ctx, store.MarkSellerPayoutPaidParams{ManualReference: &input.ManualReference, Note: nullable(input.Note), ProcessedAt: now, ProcessedBy: &actor, ID: payoutID})
		} else {
			updated, updateErr = q.MarkSellerPayoutFailed(ctx, store.MarkSellerPayoutFailedParams{Note: nullable(input.Note), ProcessedAt: now, ProcessedBy: &actor, ID: payoutID})
		}
		if pg.IsNotFound(updateErr) {
			return ErrActionNotAllowed
		}
		if updateErr != nil {
			return updateErr
		}
		kind, title, body := notification.KindPayoutPaid, "Payout completed", "Your manual payout was completed. The transfer reference is available in Payouts."
		if input.Action == "mark_failed" {
			kind, title, body = notification.KindPayoutFailed, "Payout needs attention", "Operations could not complete your payout. Open Payouts for the recorded reason."
		}
		notice, updateErr = s.notifications.CreateWithin(ctx, q, notification.Draft{RecipientUserID: updated.SellerUserID, Kind: kind, Title: title, Body: body, ResourceKind: notification.ResourcePayout, ResourceID: updated.ID, Destination: "/listings/payouts", DedupeKey: "payout:" + updated.ID.String() + ":" + updated.Status})
		return updateErr
	})
	if err != nil {
		return Payout{}, err
	}
	s.notifications.Publish(notice)
	return payoutFrom(updated), nil
}

func (s *Service) DecideRefund(ctx context.Context, actor, refundID uuid.UUID, input Decision) (Refund, error) {
	input, err := normalizeDecision(input)
	if err != nil {
		return Refund{}, err
	}
	var updated store.BuyerRefund
	var notice notification.Item
	err = s.db.Write(ctx, func(q *store.Queries) error {
		if err := requireAdmin(ctx, q, actor); err != nil {
			return err
		}
		current, err := q.FetchBuyerRefundForUpdate(ctx, refundID)
		if pg.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		now := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		if input.Action == "mark_paid" {
			updated, err = q.MarkBuyerRefundCompleted(ctx, store.MarkBuyerRefundCompletedParams{ManualReference: &input.ManualReference, Note: nullable(input.Note), ProcessedAt: now, ProcessedBy: &actor, ID: refundID})
			if err == nil {
				err = transitionRefunded(ctx, q, current.OrderID, input.ManualReference)
			}
		} else {
			updated, err = q.MarkBuyerRefundFailed(ctx, store.MarkBuyerRefundFailedParams{Note: nullable(input.Note), ProcessedAt: now, ProcessedBy: &actor, ID: refundID})
		}
		if pg.IsNotFound(err) {
			return ErrActionNotAllowed
		}
		if err != nil {
			return err
		}
		kind, title, body := notification.KindRefundPaid, "Refund completed", "Your refund was completed. The payment reference is available on your order."
		if input.Action == "mark_failed" {
			kind, title, body = notification.KindRefundFailed, "Refund delayed", "Operations could not complete your refund yet. Your case remains recorded for follow-up."
		}
		notice, err = s.notifications.CreateWithin(ctx, q, notification.Draft{RecipientUserID: updated.BuyerUserID, Kind: kind, Title: title, Body: body, ResourceKind: notification.ResourceRefund, ResourceID: updated.ID, Destination: "/purchases/" + updated.OrderID.String(), DedupeKey: "refund:" + updated.ID.String() + ":" + updated.Status})
		return err
	})
	if err != nil {
		return Refund{}, err
	}
	s.notifications.Publish(notice)
	return refundFrom(updated), nil
}

func transitionRefunded(ctx context.Context, q *store.Queries, orderID uuid.UUID, reference string) error {
	if _, err := q.TransitionOrderStatus(ctx, store.TransitionOrderStatusParams{ID: orderID, FromStatus: "refund_pending", ToStatus: "refunded"}); err != nil {
		return err
	}
	from := "refund_pending"
	return q.InsertOrderStatusEvent(ctx, store.InsertOrderStatusEventParams{OrderID: orderID, FromStatus: &from, ToStatus: "refunded", Source: "operations_payment", Reference: &reference})
}

func normalizeDecision(input Decision) (Decision, error) {
	input.ManualReference = strings.TrimSpace(input.ManualReference)
	input.Note = strings.Join(strings.Fields(input.Note), " ")
	if input.Action != "mark_paid" && input.Action != "mark_failed" {
		return Decision{}, ErrActionNotAllowed
	}
	if input.Action == "mark_paid" && input.ManualReference == "" {
		return Decision{}, invalid("manual_reference", "Enter the bank, wallet, or cash payment reference.")
	}
	if input.Action == "mark_failed" && len(input.Note) < 5 {
		return Decision{}, invalid("note", "Explain why this payment failed.")
	}
	if len(input.ManualReference) > 120 || len(input.Note) > 500 {
		return Decision{}, invalid("note", "Keep payment details under 500 characters.")
	}
	return input, nil
}

func requireAdmin(ctx context.Context, q *store.Queries, actor uuid.UUID) error {
	allowed, err := q.UserIsAdmin(ctx, actor)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func payoutFrom(row store.SellerPayout) Payout {
	return Payout{
		ID: row.ID, SellerUserID: row.SellerUserID, Amount: money.Paisa(row.AmountPaisa),
		Status: row.Status, ManualReference: value(row.ManualReference), Note: value(row.Note),
		RequestedAt: row.RequestedAt.Time, ProcessedAt: optional(row.ProcessedAt),
		Destination: DestinationSnapshot{
			Kind:              row.DestinationKind,
			AccountHolderName: row.DestinationAccountHolder,
			AccountIdentifier: row.DestinationAccountIdentifier,
			BankName:          value(row.DestinationBankName),
			MaskedIdentifier:  row.DestinationMaskedIdentifier,
		},
	}
}

func refundFrom(row store.BuyerRefund) Refund {
	return Refund{ID: row.ID, OrderID: row.OrderID, BuyerUserID: row.BuyerUserID, Amount: money.Paisa(row.AmountPaisa), Status: row.Status, ManualReference: value(row.ManualReference), Note: value(row.Note), RequestedAt: row.RequestedAt.Time, ProcessedAt: optional(row.ProcessedAt)}
}
func optional(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	item := value.Time
	return &item
}
func value(item *string) string {
	if item == nil {
		return ""
	}
	return *item
}
func nullable(item string) *string {
	if item == "" {
		return nil
	}
	return &item
}
func invalid(field, message string) error {
	return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: "invalid", Message: message}}}
}
