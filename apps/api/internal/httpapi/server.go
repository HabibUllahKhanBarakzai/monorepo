// Package httpapi is the HTTP surface.
//
// Handlers stay thin: decode, call one domain function, encode. Business rules
// never live here, because a handler is the one place they cannot be tested
// without HTTP.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/config"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/listingintake"
	"github.com/prelovedpk/preloved/apps/api/internal/marketplacesearch"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
	"github.com/prelovedpk/preloved/apps/api/internal/moderation"
	"github.com/prelovedpk/preloved/apps/api/internal/negotiation"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/order"
	"github.com/prelovedpk/preloved/apps/api/internal/paymenttracking"
	"github.com/prelovedpk/preloved/apps/api/internal/payoutdestination"
	"github.com/prelovedpk/preloved/apps/api/internal/review"
)

// SessionCookie is the cookie the browser holds. The web app's BFF re-issues it
// on its own origin; nothing in a browser ever reads the value.
const SessionCookie = "preloved_session"

type Server struct {
	accounts           *account.Service
	listings           *listing.Service
	intake             *listingintake.Service
	search             *marketplacesearch.Service
	media              *media.Service
	reviews            *moderation.Service
	offers             *negotiation.Service
	notifications      *notification.Service
	orders             *order.Service
	payments           *paymenttracking.Service
	transactionReviews *review.Service
	payoutDestinations *payoutdestination.Service
	log                *slog.Logger
	cfg                config.Config
}

func NewServer(accounts *account.Service, listings *listing.Service, intake *listingintake.Service, search *marketplacesearch.Service, media *media.Service, listingReviews *moderation.Service, offers *negotiation.Service, notifications *notification.Service, orders *order.Service, payments *paymenttracking.Service, transactionReviews *review.Service, payoutDestinations *payoutdestination.Service, log *slog.Logger, cfg config.Config) *Server {
	return &Server{accounts: accounts, listings: listings, intake: intake, search: search, media: media, reviews: listingReviews, offers: offers, notifications: notifications, orders: orders, payments: payments, transactionReviews: transactionReviews, payoutDestinations: payoutDestinations, log: log, cfg: cfg}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	// Not middleware.RealIP: it rewrites RemoteAddr from X-Forwarded-For for any
	// peer, with no trusted-proxy list, so the per-IP limit is one forged header
	// away from useless. See resolveClientIP.
	r.Use(s.resolveClientIP)
	r.Use(middleware.Recoverer)
	r.Use(s.withRequestTimeout)
	r.Use(s.allowWebOrigin)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Handle("/media/*", s.media.PublicHandler())

	r.Route("/v1", func(r chi.Router) {
		r.Post("/auth/otp/request", s.requestOtp)
		r.Post("/auth/otp/verify", s.verifyOtp)
		r.Delete("/auth/session", s.signOut)

		r.Get("/handles/{handle}/availability", s.checkHandle)
		r.Get("/storefronts/{slug}/availability", s.checkStorefrontSlug)
		r.Get("/cities", s.listCities)
		r.Get("/listing-categories", s.listListingCategories)
		r.Get("/listings", s.listPublicListings)
		r.Post("/listing-search/interpretations", s.interpretMarketplaceSearch)
		r.Get("/listings/{listingID}", s.fetchPublicListing)
		r.Get("/sellers/{handle}", s.fetchPublicSeller)
		r.Post("/payment-provider/demo/confirm", s.confirmDemoPayment)

		r.Group(func(r chi.Router) {
			r.Use(s.requireSession)
			r.Get("/me", s.fetchSelf)
			r.Patch("/me", s.completeProfile)
			r.Post("/me/seller", s.startSelling)
			r.Post("/media", s.uploadListingImage)
			r.Post("/me/listing-intake/sessions", s.createListingIntakeSession)
			r.Get("/me/listing-intake/sessions/{sessionID}", s.fetchListingIntakeSession)
			r.Post("/me/listing-intake/sessions/{sessionID}/turns", s.createListingIntakeTurn)
			r.Get("/me/listings", s.listOwnedListings)
			r.Post("/me/listings", s.createListing)
			r.Get("/me/listings/{listingID}", s.fetchOwnedListing)
			r.Patch("/me/listings/{listingID}", s.updateOwnedListing)
			r.Post("/me/listings/{listingID}/actions", s.actOnListing)
			r.Post("/me/negotiations", s.createNegotiation)
			r.Get("/me/negotiations", s.listBuyerNegotiations)
			r.Get("/me/negotiations/{negotiationID}", s.fetchBuyerNegotiation)
			r.Post("/me/negotiations/{negotiationID}/actions", s.actOnBuyerNegotiation)
			r.Get("/me/seller/negotiations", s.listSellerNegotiations)
			r.Get("/me/seller/negotiations/{negotiationID}", s.fetchSellerNegotiation)
			r.Post("/me/seller/negotiations/{negotiationID}/actions", s.actOnSellerNegotiation)
			r.Get("/me/notifications", s.listNotifications)
			r.Get("/me/notifications/unread-count", s.unreadNotificationCount)
			r.Get("/me/notifications/stream", s.streamNotifications)
			r.Post("/me/notifications/read-all", s.markAllNotificationsRead)
			r.Post("/me/notifications/{notificationID}/read", s.markNotificationRead)
			r.Post("/me/orders", s.createOrder)
			r.Get("/me/checkout/cod-option", s.fetchCODOption)
			r.Get("/me/orders", s.listBuyerOrders)
			r.Get("/me/orders/{orderID}", s.fetchOrder)
			r.Post("/me/orders/{orderID}", s.actOnBuyerOrder)
			r.Post("/me/orders/{orderID}/review", s.submitOrderReview)
			r.Get("/me/seller/orders", s.listSellerOrders)
			r.Get("/me/seller/orders/{orderID}", s.fetchSellerOrder)
			r.Post("/me/seller/orders/{orderID}", s.actOnSellerOrder)
			r.Get("/me/seller/payments", s.fetchSellerPayments)
			r.Post("/me/seller/payouts", s.requestSellerPayout)
			r.Get("/me/payout-readiness", s.fetchPayoutReadiness)
			r.Get("/me/payout-destination", s.fetchPayoutDestination)
			r.Put("/me/payout-destination", s.setPayoutDestination)
			r.Get("/maintenance/orders", s.listMaintenanceOrders)
			r.Get("/maintenance/orders/{orderID}", s.fetchMaintenanceOrder)
			r.Post("/maintenance/orders/{orderID}", s.actOnMaintenanceOrder)
			r.Get("/maintenance/payments", s.listMaintenancePayments)
			r.Post("/maintenance/payouts/{payoutID}", s.decideMaintenancePayout)
			r.Post("/maintenance/refunds/{refundID}", s.decideMaintenanceRefund)
			r.Get("/maintenance/reviews", s.listMaintenanceReviews)
			r.Post("/maintenance/reviews/{reviewID}", s.moderateReview)
			r.Get("/moderation/listings", s.listPendingModerationListings)
			r.Get("/moderation/listings/{listingID}", s.fetchPendingModerationListing)
			r.Post("/moderation/listings/{listingID}/actions", s.decidePendingModerationListing)
		})
	})

	return r
}

func (s *Server) withRequestTimeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/v1/me/notifications/stream" {
			next.ServeHTTP(w, r)
			return
		}
		middleware.Timeout(requestTimeout(r.Method, r.URL.Path, s.cfg.AITimeout))(next).ServeHTTP(w, r)
	})
}

func requestTimeout(method, path string, aiTimeout time.Duration) time.Duration {
	const defaultTimeout = 15 * time.Second
	isListingIntake := strings.HasPrefix(path, "/v1/me/listing-intake/sessions/") && strings.HasSuffix(path, "/turns")
	isMarketplaceSearch := path == "/v1/listing-search/interpretations"
	if method != http.MethodPost || (!isListingIntake && !isMarketplaceSearch) {
		return defaultTimeout
	}
	if aiTimeout <= 0 {
		return defaultTimeout
	}
	// Extraction owns its own deadline. The HTTP boundary leaves a small window
	// after it for the durable turn result or degraded fallback to be committed.
	return aiTimeout + 5*time.Second
}

// --- authentication -----------------------------------------------------------

func (s *Server) requestOtp(w http.ResponseWriter, r *http.Request) {
	body, err := decode[otpRequestBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	challenge, err := s.accounts.RequestOtp(r.Context(), account.OtpRequest{
		Phone:  body.Phone,
		Locale: body.Locale,
		IP:     clientIP(r),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}

	writeJSON(w, http.StatusAccepted, otpChallengeBody{
		ChallengeID:       challenge.ID.String(),
		MaskedPhone:       challenge.MaskedPhone,
		ExpiresAt:         rfc3339(challenge.ExpiresAt),
		ResendAvailableAt: rfc3339(challenge.ResendAvailableAt),
		AttemptsRemaining: challenge.AttemptsRemaining,
		DevCode:           challenge.DevCode,
	})
}

func (s *Server) verifyOtp(w http.ResponseWriter, r *http.Request) {
	body, err := decode[otpVerificationBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	challengeID, err := uuid.Parse(body.ChallengeID)
	if err != nil {
		s.fail(w, r, account.Invalid{Problems: []account.Problem{{
			Field: "challenge_id", Code: "malformed", Message: "Start again — this code request is not recognised.",
		}}})
		return
	}

	auth, err := s.accounts.VerifyOtp(r.Context(), account.OtpVerification{
		ChallengeID: challengeID,
		Code:        strings.TrimSpace(body.Code),
		UserAgent:   r.UserAgent(),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}

	s.setSessionCookie(w, auth.SessionToken, auth.SessionExpiresAt)
	writeJSON(w, http.StatusOK, authenticationBody{
		NextStep: string(auth.NextStep),
		User:     selfUserFrom(auth.Account),
	})
}

func (s *Server) signOut(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(SessionCookie)
	if err == nil {
		if err := s.accounts.SignOut(r.Context(), cookie.Value); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// --- account ------------------------------------------------------------------

func (s *Server) fetchSelf(w http.ResponseWriter, r *http.Request) {
	self, err := s.accounts.FetchAccount(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, selfUserFrom(self))
}

func (s *Server) completeProfile(w http.ResponseWriter, r *http.Request) {
	body, err := decode[profileCompletionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	self, err := s.accounts.CompleteProfile(r.Context(), userIDFrom(r.Context()), account.ProfileCompletion{
		Handle: body.Handle,
		Locale: body.Locale,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, selfUserFrom(self))
}

func (s *Server) checkHandle(w http.ResponseWriter, r *http.Request) {
	result, err := s.accounts.CheckHandle(r.Context(), chi.URLParam(r, "handle"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, availabilityFrom(result))
}

func (s *Server) checkStorefrontSlug(w http.ResponseWriter, r *http.Request) {
	result, err := s.accounts.CheckSlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, availabilityFrom(result))
}

// --- seller ---------------------------------------------------------------------

func (s *Server) startSelling(w http.ResponseWriter, r *http.Request) {
	body, err := decode[sellerRegistrationBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	registration := account.SellerRegistration{
		Kind: account.SellerKind(body.Kind),
		City: body.City,
		Terms: account.SellerTerms{
			ReplicaPolicy:       body.Terms.ReplicaPolicy,
			ConditionDisclosure: body.Terms.ConditionDisclosure,
			OnPlatformDealing:   body.Terms.OnPlatformDealing,
		},
		FbrStatus: body.FbrStatus,
	}
	if body.Storefront != nil {
		registration.Storefront = &account.StorefrontDraft{
			Name:      body.Storefront.Name,
			Slug:      body.Storefront.Slug,
			Bio:       derefOrEmpty(body.Storefront.Bio),
			LogoURL:   derefOrEmpty(body.Storefront.LogoURL),
			BannerURL: derefOrEmpty(body.Storefront.BannerURL),
		}
	}

	self, err := s.accounts.StartSelling(r.Context(), userIDFrom(r.Context()), registration)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, selfUserFrom(self))
}

func (s *Server) listCities(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"cities": citiesBody()})
}

// --- middleware -----------------------------------------------------------------

type contextKey string

const userIDKey contextKey = "user_id"

func (s *Server) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookie)
		if err != nil {
			s.fail(w, r, account.ErrNoSession)
			return
		}
		userID, err := s.accounts.ResolveSession(r.Context(), cookie.Value)
		if err != nil {
			// A cookie that no longer resolves is cleared on the way out, so the
			// browser stops sending a token that will never work again.
			s.clearSessionCookie(w)
			s.fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, userID)))
	})
}

// userIDFrom is only ever called behind requireSession, which is why it can
// return a value rather than a value and an ok.
func userIDFrom(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userIDKey).(uuid.UUID)
	return id
}

// allowWebOrigin permits exactly one origin. Credentialed CORS cannot use a
// wildcard, and reflecting the request's Origin header is the same thing as a
// wildcard with extra steps.
func (s *Server) allowWebOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == s.cfg.WebOrigin {
			w.Header().Set("Access-Control-Allow-Origin", s.cfg.WebOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   s.cfg.Environment == config.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cfg.Environment == config.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func derefOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
