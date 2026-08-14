package account

import (
	"context"
	"crypto/hmac"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

type OtpRequest struct {
	Phone  string
	IP     string
	Locale string
}

type Challenge struct {
	ID                uuid.UUID
	MaskedPhone       string
	ExpiresAt         time.Time
	ResendAvailableAt time.Time
	AttemptsRemaining int

	// DevCode is set only when the service is configured to echo codes, which
	// config refuses outside development. It exists so the flow can be driven
	// end to end before an SMS provider is contracted.
	DevCode *string
}

type OtpVerification struct {
	ChallengeID uuid.UUID
	Code        string
	UserAgent   string
}

type NextStep string

const (
	// ChooseHandle covers a new account and one abandoned before Stage 1.3.
	ChooseHandle NextStep = "choose_handle"
	Ready        NextStep = "ready"
)

type Authentication struct {
	NextStep         NextStep
	Account          Account
	SessionToken     string
	SessionExpiresAt time.Time
}

// errPhoneRace signals that a concurrent signup won the insert. Internal: the
// caller retries and never sees it.
var errPhoneRace = errors.New("account: concurrent signup on this number")

// RequestOtp normalises the number, applies the limits, retires any live code
// and dispatches a fresh one.
//
// It does not reveal whether the number already has an account. SIGNUP.md §1.1
// requires that an existing number routes to login rather than erroring, and a
// single passwordless flow achieves that without making this endpoint an
// account-enumeration oracle for anyone who can type a number.
func (s *Service) RequestOtp(ctx context.Context, req OtpRequest) (Challenge, error) {
	phone, err := NormalisePhone(req.Phone)
	if err != nil {
		return Challenge{}, err
	}

	locale := Locale(req.Locale)
	if !locale.Supported() {
		locale = English
	}

	// Per number first: it is the limit that protects the person whose number is
	// being used as a free SMS target, and it should bite before the shared IP
	// limit does on a carrier-NAT connection.
	if err := s.consumeRateLimit(ctx, "otp:phone:"+phone.String(), s.limits.RequestsPerPhone); err != nil {
		return Challenge{}, err
	}
	if req.IP != "" {
		if err := s.consumeRateLimit(ctx, "otp:ip:"+req.IP, s.limits.RequestsPerIP); err != nil {
			return Challenge{}, err
		}
	}

	now := s.clock.Now()
	code, err := s.newCode()
	if err != nil {
		return Challenge{}, err
	}

	expiresAt := now.Add(s.limits.CodeTTL)
	resendAt := now.Add(s.limits.ResendCooldown)

	var challenge store.OtpChallenge
	err = s.db.Write(ctx, func(q *store.Queries) error {
		// The cooldown check and the insert are one atomic step. Checked outside
		// the transaction, a burst of concurrent requests all read "no live
		// challenge", all pass, and the number receives five SMS in a second
		// despite a sixty-second cooldown.
		if err := q.LockPhoneForOtp(ctx, phone.String()); err != nil {
			return err
		}
		if err := s.enforceResendCooldown(ctx, q, phone, now); err != nil {
			return err
		}

		// Issuing a new code invalidates the previous one, in the same
		// transaction that creates the replacement — otherwise a resend widens
		// the window in which two codes are live.
		if err := q.RetireLiveOtpChallengesForPhone(ctx, phone.String()); err != nil {
			return err
		}
		challenge, err = q.InsertOtpChallenge(ctx, store.InsertOtpChallengeParams{
			Phone:             phone.String(),
			CodeHash:          s.hashOtp(phone, code),
			ExpiresAt:         timestamp(expiresAt),
			ResendAvailableAt: timestamp(resendAt),
			AttemptsRemaining: s.limits.CodeAttempts,
		})
		return err
	})
	// A cooldown rejection is the caller's answer, not a failure to wrap: the
	// rollback it causes is the point, since nothing should have been written.
	var limited RateLimited
	if errors.As(err, &limited) {
		return Challenge{}, err
	}
	if err != nil {
		return Challenge{}, fmt.Errorf("issue otp challenge: %w", err)
	}

	// Dispatched inline rather than enqueued, which is the one deliberate
	// exception to "never block a request on a third party": the user is looking
	// at the code entry screen, so a queue would only move the wait somewhere
	// they cannot see it. When the SMS provider is contracted this becomes a
	// river job with a short deadline and a WhatsApp fallback.
	if err := s.dispatch.DispatchOtp(ctx, phone.String(), code, string(locale), s.limits.CodeTTL); err != nil {
		return Challenge{}, fmt.Errorf("dispatch otp: %w", err)
	}

	result := Challenge{
		ID:                challenge.ID,
		MaskedPhone:       phone.Masked(),
		ExpiresAt:         expiresAt,
		ResendAvailableAt: resendAt,
		AttemptsRemaining: int(challenge.AttemptsRemaining),
	}
	if s.echoCode {
		result.DevCode = &code
	}
	return result, nil
}

// enforceResendCooldown runs on the caller's transaction, behind the phone lock,
// so the value it reads cannot change before the insert that follows it.
func (s *Service) enforceResendCooldown(
	ctx context.Context,
	q *store.Queries,
	phone Phone,
	now time.Time,
) error {
	latest, err := q.FetchLatestOtpChallengeForPhone(ctx, phone.String())
	if pg.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("fetch latest challenge: %w", err)
	}
	if now.Before(latest.ResendAvailableAt.Time) {
		return RateLimited{
			RetryAfter: latest.ResendAvailableAt.Time.Sub(now),
			Reason:     "resend_cooldown",
		}
	}
	return nil
}

// VerifyOtp checks a code and, on success, signs the caller in — creating the
// account on first use.
func (s *Service) VerifyOtp(ctx context.Context, verification OtpVerification) (Authentication, error) {
	challenge, err := s.db.Read().FetchOtpChallenge(ctx, verification.ChallengeID)
	if pg.IsNotFound(err) {
		return Authentication{}, invalid(Problem{Field: "code", Code: "challenge_unknown", Message: "Start again — this code request has expired."})
	}
	if err != nil {
		return Authentication{}, fmt.Errorf("fetch challenge: %w", err)
	}

	now := s.clock.Now()
	switch {
	case challenge.ConsumedAt.Valid:
		// A replayed correct code lands here. Treated as spent rather than
		// wrong, so the honest "I double-tapped submit" case gets a message that
		// tells them what to do.
		return Authentication{}, invalid(Problem{Field: "code", Code: "code_already_used", Message: "That code has already been used. Request a new one."})
	case !now.Before(challenge.ExpiresAt.Time):
		return Authentication{}, invalid(Problem{Field: "code", Code: "code_expired", Message: "That code has expired. Request a new one."})
	}

	// Spending the attempt is its own transaction: a wrong guess must cost an
	// attempt even though the surrounding operation goes on to fail. Folded into
	// the verification transaction, the rollback would refund every wrong guess
	// and the three-attempt limit would never bite.
	var spent store.OtpChallenge
	err = s.db.Write(ctx, func(q *store.Queries) error {
		var err error
		spent, err = q.SpendOtpAttempt(ctx, challenge.ID)
		return err
	})
	if pg.IsNotFound(err) {
		return Authentication{}, invalid(Problem{Field: "code", Code: "attempts_exhausted", Message: "Too many wrong codes. Request a new one."})
	}
	if err != nil {
		return Authentication{}, fmt.Errorf("spend attempt: %w", err)
	}

	phone := Phone(challenge.Phone)
	if !hmac.Equal(spent.CodeHash, s.hashOtp(phone, verification.Code)) {
		return Authentication{}, invalid(Problem{
			Field:   "code",
			Code:    "code_incorrect",
			Message: attemptsMessage(int(spent.AttemptsRemaining)),
		})
	}

	userID, err := s.claimAccount(ctx, challenge.ID, phone)
	if errors.Is(err, errPhoneRace) {
		// The losing side of a concurrent signup. Exactly one account exists by
		// now; adopt it rather than failing a caller who did nothing wrong.
		userID, err = s.adoptExistingAccount(ctx, phone)
	}
	if err != nil {
		return Authentication{}, err
	}

	token, expiresAt, err := s.IssueSession(ctx, userID, verification.UserAgent)
	if err != nil {
		return Authentication{}, err
	}
	account, err := s.FetchAccount(ctx, userID)
	if err != nil {
		return Authentication{}, err
	}

	step := Ready
	if !account.ProfileComplete() {
		step = ChooseHandle
	}
	return Authentication{
		NextStep:         step,
		Account:          account,
		SessionToken:     token,
		SessionExpiresAt: expiresAt,
	}, nil
}

// claimAccount consumes the challenge and resolves the account in one
// transaction, so a crash cannot leave a spent code with no account or an
// account reachable by a code that was never spent.
func (s *Service) claimAccount(ctx context.Context, challengeID uuid.UUID, phone Phone) (uuid.UUID, error) {
	var userID uuid.UUID

	err := s.db.Write(ctx, func(q *store.Queries) error {
		// The `consumed_at is null` predicate is the replay defence: if a
		// concurrent verify already consumed this challenge, no row comes back.
		if _, err := q.ConsumeOtpChallenge(ctx, challengeID); err != nil {
			if pg.IsNotFound(err) {
				return invalid(Problem{Field: "code", Code: "code_already_used", Message: "That code has already been used. Request a new one."})
			}
			return err
		}

		existing, err := q.FetchUserByPhone(ctx, phone.String())
		switch {
		case err == nil:
			if existing.DeletedAt.Valid {
				return ErrAccountClosed
			}
			userID = existing.ID
			return nil
		case !pg.IsNotFound(err):
			return err
		}

		created, err := q.InsertUser(ctx, store.InsertUserParams{
			Phone:  phone.String(),
			Locale: string(English),
		})
		if err != nil {
			if pg.IsUniqueViolation(err, "") {
				return errPhoneRace
			}
			return err
		}

		// One transaction creates both the account and its wallet. Separating
		// them produces users without wallets and payouts that fail at the worst
		// possible moment.
		if _, err := q.OpenUserWallet(ctx, &created.ID); err != nil {
			return err
		}
		userID = created.ID
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	return userID, nil
}

func (s *Service) adoptExistingAccount(ctx context.Context, phone Phone) (uuid.UUID, error) {
	existing, err := s.db.Read().FetchUserByPhone(ctx, phone.String())
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve concurrent signup: %w", err)
	}
	if existing.DeletedAt.Valid {
		return uuid.Nil, ErrAccountClosed
	}
	return existing.ID, nil
}

func attemptsMessage(remaining int) string {
	switch remaining {
	case 0:
		return "That code is not right. Request a new one."
	case 1:
		return "That code is not right. One attempt left."
	default:
		return fmt.Sprintf("That code is not right. %d attempts left.", remaining)
	}
}
