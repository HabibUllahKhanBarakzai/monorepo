package account

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

// OtpDispatcher is declared here, where it is consumed, rather than exported
// wide by the notify package. This package needs one verb; notify should not
// have to guess which of its capabilities anyone depends on.
type OtpDispatcher interface {
	DispatchOtp(ctx context.Context, phone, code, locale string, ttl time.Duration) error
}

// Limits gathers every number the signup flow argues about, so that changing the
// resend cooldown is a config decision rather than an archaeology exercise.
type Limits struct {
	CodeTTL        time.Duration
	CodeAttempts   int16
	ResendCooldown time.Duration

	// Per-number and per-IP, over one fixed window. Both are needed: the per-IP
	// limit alone lets a distributed attacker grind one number, and the
	// per-number limit alone lets one host enumerate the whole range.
	RequestsPerPhone int32
	RequestsPerIP    int32
	RateWindow       time.Duration

	SessionTTL time.Duration
}

func DefaultLimits() Limits {
	return Limits{
		CodeTTL:        5 * time.Minute,
		CodeAttempts:   3,
		ResendCooldown: 60 * time.Second,

		// Generous enough for a genuine user who mistypes their number twice and
		// then waits out a slow SMS, tight enough that the number is not a free
		// SMS gateway.
		RequestsPerPhone: 5,
		RequestsPerIP:    20,
		RateWindow:       15 * time.Minute,

		SessionTTL: 30 * 24 * time.Hour,
	}
}

type Service struct {
	db       *pg.DB
	clock    clock.Clock
	dispatch OtpDispatcher
	pepper   []byte
	limits   Limits

	// echoCode returns the OTP in the API response. Development only; config
	// refuses to set it in production.
	echoCode bool

	// newCode is injected so a journey test can pin the code instead of reading
	// it back out of a log line.
	newCode func() (string, error)
}

func NewService(db *pg.DB, c clock.Clock, dispatch OtpDispatcher, pepper []byte, limits Limits, echoCode bool) *Service {
	return &Service{
		db:       db,
		clock:    c,
		dispatch: dispatch,
		pepper:   pepper,
		limits:   limits,
		echoCode: echoCode,
		newCode:  randomSixDigitCode,
	}
}

// UseCodeGenerator replaces code generation. Test seam only.
func (s *Service) UseCodeGenerator(gen func() (string, error)) { s.newCode = gen }

// SealCode produces the digest this service would store for a code.
//
// Exported for fixture builders that need to plant a challenge directly — the
// concurrent-signup journey needs two live challenges on one number, which the
// API deliberately refuses to produce. Nothing in the request path calls it.
func (s *Service) SealCode(phone Phone, code string) []byte { return s.hashOtp(phone, code) }

// FetchAccount loads the read model behind SelfUser.
func (s *Service) FetchAccount(ctx context.Context, userID uuid.UUID) (Account, error) {
	row, err := s.db.Read().FetchAccount(ctx, userID)
	if err != nil {
		if pg.IsNotFound(err) {
			return Account{}, ErrNoSession
		}
		return Account{}, fmt.Errorf("fetch account: %w", err)
	}
	return accountFrom(row), nil
}

// IssueSession mints a session token. The raw token is returned once and only
// its digest is stored, so a dumped sessions table cannot be replayed.
func (s *Service) IssueSession(ctx context.Context, userID uuid.UUID, userAgent string) (string, time.Time, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, fmt.Errorf("generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expiresAt := s.clock.Now().Add(s.limits.SessionTTL)

	err := s.db.Write(ctx, func(q *store.Queries) error {
		_, err := q.InsertSession(ctx, store.InsertSessionParams{
			UserID:    userID,
			TokenHash: hashToken(token),
			ExpiresAt: timestamp(expiresAt),
			UserAgent: optional(userAgent),
		})
		return err
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("insert session: %w", err)
	}
	return token, expiresAt, nil
}

// ResolveSession turns a cookie value into a user id.
//
// Expired, revoked, and belonging-to-a-deleted-account all collapse to
// ErrNoSession — the query decides, and the caller gets no oracle for which.
func (s *Service) ResolveSession(ctx context.Context, token string) (uuid.UUID, error) {
	if token == "" {
		return uuid.Nil, ErrNoSession
	}
	row, err := s.db.Read().FetchLiveSessionUser(ctx, store.FetchLiveSessionUserParams{
		TokenHash: hashToken(token),
		AsOf:      timestamp(s.clock.Now()),
	})
	if err != nil {
		if pg.IsNotFound(err) {
			return uuid.Nil, ErrNoSession
		}
		return uuid.Nil, fmt.Errorf("resolve session: %w", err)
	}
	return row.UserID, nil
}

// SignOut revokes one session. Revoking an already-revoked or unknown token is
// not an error: the caller's intent is satisfied either way.
func (s *Service) SignOut(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.db.Write(ctx, func(q *store.Queries) error {
		return q.RevokeSession(ctx, hashToken(token))
	})
}

// consumeRateLimit records one hit and reports whether the limit is now blown.
//
// It runs in its own transaction on purpose. Folded into the caller's
// transaction, a rate-limit rejection would roll back the very increment that
// produced it, and the limit would never bite.
func (s *Service) consumeRateLimit(ctx context.Context, bucket string, limit int32) error {
	now := s.clock.Now()
	windowStart := now.Truncate(s.limits.RateWindow)

	var hits int32
	err := s.db.Write(ctx, func(q *store.Queries) error {
		var err error
		hits, err = q.CountRateLimitHit(ctx, store.CountRateLimitHitParams{
			Bucket:      bucket,
			WindowStart: timestamp(windowStart),
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("count rate limit hit: %w", err)
	}
	if hits > limit {
		return RateLimited{
			RetryAfter: windowStart.Add(s.limits.RateWindow).Sub(now),
			Reason:     bucket,
		}
	}
	return nil
}

// hashOtp binds the code to the number it was sent to, under a server-held
// pepper. Without the binding, a code observed for one number could be replayed
// against a challenge issued for another.
func (s *Service) hashOtp(phone Phone, code string) []byte {
	mac := hmac.New(sha256.New, s.pepper)
	mac.Write([]byte(phone))
	mac.Write([]byte{':'})
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func randomSixDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate otp code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func timestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// optional maps the empty string to SQL NULL. Storing "" and NULL in the same
// nullable column produces two ways to say "absent".
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
