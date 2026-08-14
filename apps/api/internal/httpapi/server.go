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
	"github.com/prelovedpk/preloved/apps/api/internal/media"
)

// SessionCookie is the cookie the browser holds. The web app's BFF re-issues it
// on its own origin; nothing in a browser ever reads the value.
const SessionCookie = "preloved_session"

type Server struct {
	accounts *account.Service
	listings *listing.Service
	media    *media.Service
	log      *slog.Logger
	cfg      config.Config
}

func NewServer(accounts *account.Service, listings *listing.Service, media *media.Service, log *slog.Logger, cfg config.Config) *Server {
	return &Server{accounts: accounts, listings: listings, media: media, log: log, cfg: cfg}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	// Not middleware.RealIP: it rewrites RemoteAddr from X-Forwarded-For for any
	// peer, with no trusted-proxy list, so the per-IP limit is one forged header
	// away from useless. See resolveClientIP.
	r.Use(s.resolveClientIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))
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
		r.Get("/listings/{listingID}", s.fetchPublicListing)

		r.Group(func(r chi.Router) {
			r.Use(s.requireSession)
			r.Get("/me", s.fetchSelf)
			r.Patch("/me", s.completeProfile)
			r.Post("/me/seller", s.startSelling)
			r.Post("/media", s.uploadListingImage)
			r.Get("/me/listings", s.listOwnedListings)
			r.Post("/me/listings", s.createListing)
			r.Get("/me/listings/{listingID}", s.fetchOwnedListing)
			r.Patch("/me/listings/{listingID}", s.updateOwnedListing)
			r.Post("/me/listings/{listingID}/actions", s.actOnListing)
		})
	})

	return r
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
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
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
