package order

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/money"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

type Service struct {
	db            *pg.DB
	clock         clock.Clock
	provider      PaymentProvider
	notifications *notification.Service
}

func NewService(db *pg.DB, currentClock clock.Clock, provider PaymentProvider, notifications *notification.Service) *Service {
	return &Service{db: db, clock: currentClock, provider: provider, notifications: notifications}
}

func (s *Service) Start(ctx context.Context, buyerUserID uuid.UUID, draft Draft) (Item, error) {
	normalized, err := normalizeDraft(draft)
	if err != nil {
		return Item{}, err
	}

	var created store.Order
	var attempt store.PaymentAttempt
	var alreadyExists bool
	err = s.db.Write(ctx, func(q *store.Queries) error {
		existing, fetchErr := q.FetchOrderByIdempotency(ctx, store.FetchOrderByIdempotencyParams{
			BuyerUserID: buyerUserID, IdempotencyKey: normalized.IdempotencyKey,
		})
		if fetchErr == nil {
			created = existing
			alreadyExists = true
			attempt, fetchErr = q.FetchLatestPaymentAttempt(ctx, existing.ID)
			return fetchErr
		}
		if !pg.IsNotFound(fetchErr) {
			return fetchErr
		}

		offer, fetchErr := q.FetchCheckoutOfferForUpdate(ctx, normalized.ListingID)
		if pg.IsNotFound(fetchErr) {
			return ErrListingUnavailable
		}
		if fetchErr != nil {
			return fetchErr
		}
		if offer.SellerUserID == buyerUserID {
			return ErrOwnListing
		}
		if offer.ListingStatus != "published" || offer.QuantityAvailable < 1 {
			return ErrListingUnavailable
		}

		itemPricePKR := offer.PricePkr
		var negotiationOfferID *uuid.UUID
		if normalized.AcceptedOfferID != nil {
			claimed, claimErr := q.ClaimAcceptedNegotiationOffer(ctx, store.ClaimAcceptedNegotiationOfferParams{
				ConvertedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, ID: *normalized.AcceptedOfferID,
				BuyerUserID: buyerUserID, ListingID: offer.ListingID, VariantID: offer.VariantID,
			})
			if pg.IsNotFound(claimErr) {
				return ErrAcceptedOfferUnavailable
			}
			if claimErr != nil {
				return claimErr
			}
			itemPricePKR = claimed.AmountPkr
			negotiationOfferID = &claimed.ID
		}

		if _, reserveErr := q.ReserveListingInventory(ctx, store.ReserveListingInventoryParams{ID: offer.ListingID, Quantity: 1}); reserveErr != nil {
			if pg.IsNotFound(reserveErr) {
				return ErrListingUnavailable
			}
			return reserveErr
		}

		itemPrice := money.Paisa(itemPricePKR * 100)
		protection := BuyerProtectionRate.Of(itemPrice) + BuyerProtectionFlat
		delivery := deliveryFee(normalized.DeliveryMethod)
		var codOption CODOption
		if normalized.PaymentMethod == PaymentCOD {
			completedPrepaid, countErr := q.CountCompletedPrepaidOrdersForBuyer(ctx, buyerUserID)
			if countErr != nil {
				return countErr
			}
			codOption = planCODOption(itemPrice, delivery, protection, completedPrepaid, offer.ListingCodEnabled, offer.SellerCodEnabled, money.Paisa(offer.SellerCodCeilingPaisa))
			if normalized.DeliveryMethod != DeliveryHome {
				return codUnavailable("home_delivery_required")
			}
			if !codOption.Eligible {
				return codUnavailable(codOption.Reason)
			}
		}
		landmark := nullable(normalized.Address.Landmark)
		created, fetchErr = q.InsertOrder(ctx, store.InsertOrderParams{
			BuyerUserID: buyerUserID, SellerUserID: offer.SellerUserID, ListingID: offer.ListingID,
			VariantID: offer.VariantID, ItemTitle: offer.Title, VariantName: offer.VariantName,
			PaymentMethod:  string(normalized.PaymentMethod),
			DeliveryMethod: string(normalized.DeliveryMethod), ItemPricePaisa: int64(itemPrice),
			DeliveryFeePaisa: int64(delivery), BuyerProtectionPaisa: int64(protection),
			TotalPaisa: int64(itemPrice + protection + delivery), RecipientFirstName: normalized.Address.FirstName,
			RecipientLastName: normalized.Address.LastName, DeliveryAddress: normalized.Address.Line,
			DeliveryCity: normalized.Address.City, DeliveryLandmark: landmark,
			CourierPhone: normalized.Address.Phone, Provider: s.provider.Name(), IdempotencyKey: normalized.IdempotencyKey,
			PaymentExpiresAt:   pgtype.Timestamptz{Time: s.clock.Now().Add(PaymentWindow), Valid: true},
			NegotiationOfferID: negotiationOfferID,
		})
		if fetchErr != nil {
			return fetchErr
		}
		if normalized.PaymentMethod == PaymentCOD {
			if fetchErr = q.InsertCODRecord(ctx, store.InsertCODRecordParams{OrderID: created.ID, AdvancePaisa: int64(codOption.Advance), AmountDuePaisa: int64(codOption.AmountDue), BuyerTrustCeilingPaisa: int64(codOption.BuyerTrustCeiling), SellerCeilingPaisa: int64(codOption.SellerCeiling)}); fetchErr != nil {
				return fetchErr
			}
		}
		attempt, fetchErr = q.InsertPaymentAttempt(ctx, store.InsertPaymentAttemptParams{OrderID: created.ID, Provider: s.provider.Name()})
		if fetchErr != nil {
			return fetchErr
		}
		return q.InsertOrderStatusEvent(ctx, store.InsertOrderStatusEventParams{
			OrderID: created.ID, ToStatus: string(StatusPendingPayment), Source: "checkout",
		})
	})
	if err != nil {
		return Item{}, err
	}
	if alreadyExists {
		return s.enrich(ctx, itemFrom(created, attempt))
	}

	hosted, err := s.provider.CreateHostedCheckout(ctx, HostedCheckoutRequest{
		OrderID: created.ID, AttemptID: attempt.ID, IdempotencyKey: normalized.IdempotencyKey,
		Amount: checkoutCharge(created), PaymentMethod: normalized.PaymentMethod,
	})
	if err != nil {
		s.failStart(ctx, created, attempt, "provider_unavailable")
		return Item{}, ErrProviderUnavailable
	}
	providerReference, redirectURL := hosted.Reference, hosted.RedirectURL
	err = s.db.Write(ctx, func(q *store.Queries) error {
		var updateErr error
		attempt, updateErr = q.MarkPaymentRedirectReady(ctx, store.MarkPaymentRedirectReadyParams{
			ID: attempt.ID, ProviderReference: &providerReference, RedirectUrl: &redirectURL,
			DemoTokenDigest: hosted.AuthorizationHash,
		})
		return updateErr
	})
	if err != nil {
		s.failStart(ctx, created, attempt, "redirect_persistence_failed")
		return Item{}, fmt.Errorf("persist hosted checkout: %w", err)
	}
	return s.enrich(ctx, itemFrom(created, attempt))
}

func (s *Service) Fetch(ctx context.Context, buyerUserID, orderID uuid.UUID) (Item, error) {
	row, err := s.db.Read().FetchOrderForBuyer(ctx, store.FetchOrderForBuyerParams{ID: orderID, BuyerUserID: buyerUserID})
	if pg.IsNotFound(err) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, fmt.Errorf("fetch buyer order: %w", err)
	}
	attempt, err := s.db.Read().FetchLatestPaymentAttempt(ctx, row.ID)
	if err != nil {
		return Item{}, fmt.Errorf("fetch payment attempt: %w", err)
	}
	return s.enrich(ctx, itemFrom(row, attempt))
}

func (s *Service) ListBuyer(ctx context.Context, buyerUserID uuid.UUID) ([]Item, error) {
	rows, err := s.db.Read().ListOrdersForBuyer(ctx, buyerUserID)
	return s.items(ctx, rows, err)
}

func (s *Service) ListSeller(ctx context.Context, sellerUserID uuid.UUID) ([]Item, error) {
	rows, err := s.db.Read().ListOrdersForSeller(ctx, sellerUserID)
	return s.items(ctx, rows, err)
}

func (s *Service) FetchSeller(ctx context.Context, sellerUserID, orderID uuid.UUID) (Item, error) {
	row, err := s.db.Read().FetchOrderForSeller(ctx, store.FetchOrderForSellerParams{ID: orderID, SellerUserID: sellerUserID})
	if pg.IsNotFound(err) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, fmt.Errorf("fetch seller order: %w", err)
	}
	attempt, err := s.db.Read().FetchLatestPaymentAttempt(ctx, row.ID)
	if err != nil {
		return Item{}, err
	}
	return s.enrich(ctx, itemFrom(row, attempt))
}

func (s *Service) ListMaintenance(ctx context.Context, actorUserID uuid.UUID, status Status) ([]Item, error) {
	if err := s.requireAdmin(ctx, s.db.Read(), actorUserID); err != nil {
		return nil, err
	}
	rows, err := s.db.Read().ListOrdersForMaintenance(ctx, string(status))
	return s.items(ctx, rows, err)
}

func (s *Service) FetchMaintenance(ctx context.Context, actorUserID, orderID uuid.UUID) (Item, error) {
	if err := s.requireAdmin(ctx, s.db.Read(), actorUserID); err != nil {
		return Item{}, err
	}
	row, err := s.db.Read().FetchOrderForMaintenance(ctx, orderID)
	if pg.IsNotFound(err) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, err
	}
	attempt, err := s.db.Read().FetchLatestPaymentAttempt(ctx, row.ID)
	if err != nil {
		return Item{}, err
	}
	return s.enrich(ctx, itemFrom(row, attempt))
}

// ConfirmDemoPayment simulates the provider-side authorization callback in
// development. It does not use the buyer session; possession of the one-time
// provider token is the authority, as a real signed webhook would be.
func (s *Service) ConfirmDemoPayment(ctx context.Context, attemptID uuid.UUID, token string) (Item, error) {
	if err := s.ExpireStale(ctx, 100); err != nil {
		return Item{}, fmt.Errorf("expire stale checkout before confirmation: %w", err)
	}
	var paid store.Order
	var attempt store.PaymentAttempt
	var notices []notification.Item
	err := s.db.Write(ctx, func(q *store.Queries) error {
		var err error
		attempt, err = q.FetchPaymentAttemptForUpdate(ctx, attemptID)
		if pg.IsNotFound(err) {
			return ErrInvalidProviderToken
		}
		if err != nil {
			return err
		}
		if attempt.Provider != "demo_hosted" || !validProviderToken(token, attempt.DemoTokenDigest) {
			return ErrInvalidProviderToken
		}
		paid, err = q.FetchOrderForUpdate(ctx, attempt.OrderID)
		if err != nil {
			return err
		}
		if (paid.Status == string(StatusPaid) || paid.Status == string(StatusCODConfirmed)) && attempt.Status == "paid" {
			return nil
		}
		if paid.Status != string(StatusPendingPayment) || (attempt.Status != "pending" && attempt.Status != "redirect_ready") {
			return ErrInvalidProviderToken
		}
		if _, err = q.MarkPaymentAttemptPaid(ctx, attempt.ID); err != nil {
			return err
		}
		paidAt := pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}
		if paid.PaymentMethod == string(PaymentCOD) {
			paid, err = q.MarkOrderCODConfirmed(ctx, store.MarkOrderCODConfirmedParams{PaidAt: paidAt, ID: paid.ID})
			if err == nil {
				err = q.ConfirmCODAdvance(ctx, store.ConfirmCODAdvanceParams{ConfirmedAt: paidAt, OrderID: paid.ID})
			}
		} else {
			paid, err = q.MarkOrderPaid(ctx, store.MarkOrderPaidParams{PaidAt: paidAt, ID: paid.ID})
		}
		if err != nil {
			return err
		}
		if paid.PaymentMethod != string(PaymentCOD) {
			if err = q.InsertHeldSellerEarning(ctx, store.InsertHeldSellerEarningParams{OrderID: paid.ID, SellerUserID: paid.SellerUserID, AmountPaisa: paid.ItemPricePaisa}); err != nil {
				return err
			}
		}
		if _, err = q.CaptureOrderInventory(ctx, store.CaptureOrderInventoryParams{ListingID: paid.ListingID, VariantID: paid.VariantID}); err != nil {
			return err
		}
		if paid.NegotiationOfferID != nil {
			if err = q.MarkNegotiationOfferPurchased(ctx, store.MarkNegotiationOfferPurchasedParams{
				PurchasedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, ID: *paid.NegotiationOfferID,
			}); err != nil {
				return err
			}
		}
		closed, err := q.CloseCompetingNegotiations(ctx, store.CloseCompetingNegotiationsParams{
			ListingID: paid.ListingID, ClosedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true},
		})
		if err != nil {
			return err
		}
		for _, thread := range closed {
			notice, createErr := s.notifications.CreateWithin(ctx, q, notification.Draft{
				RecipientUserID: thread.BuyerUserID, Kind: notification.KindCompetingOfferLost,
				Title: "Item sold", Body: "This item sold to another buyer, so your offer conversation is now closed.",
				ResourceKind: notification.ResourceNegotiation, ResourceID: thread.ID,
				Destination: "/offers/" + thread.ID.String(),
				DedupeKey:   "listing:" + paid.ListingID.String() + ":sold:" + thread.ID.String(),
			})
			if createErr != nil {
				return createErr
			}
			notices = append(notices, notice)
		}
		from := string(StatusPendingPayment)
		to := StatusPaid
		if paid.PaymentMethod == string(PaymentCOD) {
			to = StatusCODConfirmed
		}
		return q.InsertOrderStatusEvent(ctx, store.InsertOrderStatusEventParams{
			OrderID: paid.ID, FromStatus: &from, ToStatus: string(to), Source: "provider_webhook",
			Reference: attempt.ProviderReference,
		})
	})
	if err != nil {
		return Item{}, err
	}
	s.notifications.Publish(notices...)
	attempt.Status = "paid"
	return s.enrich(ctx, itemFrom(paid, attempt))
}

// ExpireStale releases inventory held by abandoned hosted sessions. The query
// uses SKIP LOCKED, so this is safe to run concurrently on every API instance.
func (s *Service) ExpireStale(ctx context.Context, batchLimit int32) error {
	if batchLimit < 1 {
		return nil
	}
	return s.db.Write(ctx, func(q *store.Queries) error {
		return q.ExpirePendingOrders(ctx, store.ExpirePendingOrdersParams{
			ExpiredBefore: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, BatchLimit: batchLimit,
		})
	})
}

// CompleteInspectionWindows releases uncontested orders after buyer protection ends.
func (s *Service) CompleteInspectionWindows(ctx context.Context, batchLimit int32) error {
	if batchLimit < 1 {
		return nil
	}
	return s.db.Write(ctx, func(q *store.Queries) error {
		return q.CompleteInspectionWindows(ctx, store.CompleteInspectionWindowsParams{
			ExpiredBefore: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, BatchLimit: batchLimit,
		})
	})
}

func (s *Service) failStart(ctx context.Context, created store.Order, attempt store.PaymentAttempt, code string) {
	_ = s.db.Write(ctx, func(q *store.Queries) error {
		if err := q.MarkPaymentAttemptFailed(ctx, store.MarkPaymentAttemptFailedParams{ID: attempt.ID, FailureCode: &code}); err != nil {
			return err
		}
		if err := q.MarkOrderPaymentFailed(ctx, created.ID); err != nil {
			return err
		}
		_, err := q.ReleaseListingInventory(ctx, store.ReleaseListingInventoryParams{ID: created.ListingID, Quantity: 1})
		if err != nil {
			return err
		}
		if created.NegotiationOfferID != nil {
			return q.ReleaseCheckoutNegotiationOffer(ctx, store.ReleaseCheckoutNegotiationOfferParams{
				ReleasedAt: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}, ID: *created.NegotiationOfferID,
			})
		}
		return nil
	})
}

func normalizeDraft(draft Draft) (Draft, error) {
	draft.Address.FirstName = strings.TrimSpace(draft.Address.FirstName)
	draft.Address.LastName = strings.TrimSpace(draft.Address.LastName)
	draft.Address.Line = strings.TrimSpace(draft.Address.Line)
	draft.Address.City = strings.ToLower(strings.TrimSpace(draft.Address.City))
	draft.Address.Landmark = strings.TrimSpace(draft.Address.Landmark)

	problems := make([]validation.Problem, 0)
	if draft.ListingID == uuid.Nil {
		problems = append(problems, validation.Problem{Field: "listing_id", Code: "required", Message: "Choose an item to buy."})
	}
	if draft.IdempotencyKey == uuid.Nil {
		problems = append(problems, validation.Problem{Field: "idempotency_key", Code: "required", Message: "Restart checkout and try again."})
	}
	if draft.PaymentMethod != PaymentCard && draft.PaymentMethod != PaymentWallet && draft.PaymentMethod != PaymentCOD {
		problems = append(problems, validation.Problem{Field: "payment_method", Code: "unknown", Message: "Choose card, mobile wallet, or cash on delivery."})
	}
	if draft.DeliveryMethod != DeliveryHome && draft.DeliveryMethod != DeliveryPickup {
		problems = append(problems, validation.Problem{Field: "delivery_method", Code: "unknown", Message: "Choose a delivery method."})
	}
	problems = append(problems, requiredText("address.first_name", draft.Address.FirstName, "Enter the recipient’s first name.")...)
	problems = append(problems, requiredText("address.last_name", draft.Address.LastName, "Enter the recipient’s last name.")...)
	problems = append(problems, requiredText("address.line", draft.Address.Line, "Enter the delivery address.")...)
	if _, ok := geo.FindCity(draft.Address.City); !ok {
		problems = append(problems, validation.Problem{Field: "address.city", Code: "unknown", Message: "Choose a supported city."})
	}
	phone, phoneErr := account.NormalisePhone(draft.Address.Phone)
	if phoneErr != nil {
		problems = append(problems, validation.Problem{Field: "address.phone", Code: "phone_unrecognised", Message: "Enter a Pakistani mobile number for the courier."})
	} else {
		draft.Address.Phone = phone.String()
	}
	if len(problems) > 0 {
		return Draft{}, validation.Invalid{Problems: problems}
	}
	return draft, nil
}

func requiredText(field, value, message string) []validation.Problem {
	if value == "" {
		return []validation.Problem{{Field: field, Code: "required", Message: message}}
	}
	if len([]rune(value)) > 200 {
		return []validation.Problem{{Field: field, Code: "too_long", Message: "Keep this under 200 characters."}}
	}
	return nil
}

func deliveryFee(method DeliveryMethod) money.Paisa {
	if method == DeliveryPickup {
		return PickupDeliveryFee
	}
	return HomeDeliveryFee
}

func (s *Service) CODOptions(ctx context.Context, buyerUserID, listingID uuid.UUID, acceptedOfferID *uuid.UUID) (CODOption, error) {
	offer, err := s.db.Read().FetchCODCheckoutOffer(ctx, listingID)
	if pg.IsNotFound(err) || offer.ListingStatus != "published" || offer.QuantityAvailable < 1 {
		return CODOption{}, ErrListingUnavailable
	}
	if err != nil {
		return CODOption{}, err
	}
	completed, err := s.db.Read().CountCompletedPrepaidOrdersForBuyer(ctx, buyerUserID)
	if err != nil {
		return CODOption{}, err
	}
	itemPricePKR := offer.PricePkr
	if acceptedOfferID != nil {
		acceptedPrice, priceErr := s.db.Read().FetchAcceptedCODPrice(ctx, store.FetchAcceptedCODPriceParams{AcceptedOfferID: *acceptedOfferID, BuyerUserID: buyerUserID, ListingID: listingID, AsOf: pgtype.Timestamptz{Time: s.clock.Now(), Valid: true}})
		if pg.IsNotFound(priceErr) {
			return CODOption{}, ErrAcceptedOfferUnavailable
		}
		if priceErr != nil {
			return CODOption{}, priceErr
		}
		itemPricePKR = acceptedPrice
	}
	item := money.Paisa(itemPricePKR * 100)
	delivery := HomeDeliveryFee
	protection := BuyerProtectionRate.Of(item) + BuyerProtectionFlat
	return planCODOption(item, delivery, protection, completed, offer.ListingCodEnabled, offer.SellerCodEnabled, money.Paisa(offer.SellerCodCeilingPaisa)), nil
}

func planCODOption(item, delivery, protection money.Paisa, completedPrepaid int64, listingEnabled, sellerEnabled bool, sellerCeiling money.Paisa) CODOption {
	trustCeiling := codTrustCeiling(completedPrepaid)
	result := CODOption{Advance: delivery, AmountDue: item + protection, BuyerTrustCeiling: trustCeiling, SellerCeiling: sellerCeiling}
	switch {
	case completedPrepaid < 1:
		result.Reason = "prepaid_history_required"
	case !sellerEnabled:
		result.Reason = "seller_disabled"
	case !listingEnabled:
		result.Reason = "listing_disabled"
	case item > sellerCeiling:
		result.Reason = "seller_ceiling_exceeded"
	case item > trustCeiling:
		result.Reason = "buyer_ceiling_exceeded"
	default:
		result.Eligible, result.Reason = true, "eligible"
	}
	return result
}

func codTrustCeiling(completed int64) money.Paisa {
	if completed >= 10 {
		return 25_000_000
	}
	if completed >= 3 {
		return 10_000_000
	}
	if completed >= 1 {
		return 2_500_000
	}
	return 0
}

func codUnavailable(reason string) error {
	return validation.Invalid{Problems: []validation.Problem{{Field: "payment_method", Code: reason, Message: "Cash on delivery is unavailable for this order."}}}
}

func checkoutCharge(order store.Order) money.Paisa {
	if order.PaymentMethod == string(PaymentCOD) {
		return money.Paisa(order.DeliveryFeePaisa)
	}
	return money.Paisa(order.TotalPaisa)
}

func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func validProviderToken(token string, stored []byte) bool {
	digest := sha256.Sum256([]byte(token))
	return len(stored) == sha256.Size && subtle.ConstantTimeCompare(digest[:], stored) == 1
}

func itemFrom(row store.Order, attempt store.PaymentAttempt) Item {
	item := Item{
		ID: row.ID, BuyerUserID: row.BuyerUserID, SellerUserID: row.SellerUserID,
		ListingID: row.ListingID, VariantID: row.VariantID, Status: Status(row.Status),
		ItemTitle: row.ItemTitle, VariantName: row.VariantName,
		PaymentMethod: PaymentMethod(row.PaymentMethod), DeliveryMethod: DeliveryMethod(row.DeliveryMethod),
		ItemPrice: money.Paisa(row.ItemPricePaisa), DeliveryFee: money.Paisa(row.DeliveryFeePaisa),
		BuyerProtectionFee: money.Paisa(row.BuyerProtectionPaisa), Total: money.Paisa(row.TotalPaisa),
		Address: Address{FirstName: row.RecipientFirstName, LastName: row.RecipientLastName,
			Line: row.DeliveryAddress, City: row.DeliveryCity, Landmark: value(row.DeliveryLandmark), Phone: row.CourierPhone},
		Provider: row.Provider, PaymentAttemptID: attempt.ID, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
		PaymentExpiresAt: row.PaymentExpiresAt.Time, NegotiationOfferID: row.NegotiationOfferID,
	}
	if attempt.RedirectUrl != nil {
		item.ProviderRedirectURL = *attempt.RedirectUrl
	}
	if row.PaidAt.Valid {
		paidAt := row.PaidAt.Time
		item.PaidAt = &paidAt
	}
	return item
}

func value(pointer *string) string {
	if pointer == nil {
		return ""
	}
	return *pointer
}
