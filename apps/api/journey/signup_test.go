// Package journey holds system-of-system tests: the real router, the real
// domain package, the real Postgres schema, driven over HTTP the way the web app
// drives it.
//
// The cases here are the ones enumerated under "Auth and onboarding" in
// docs/TESTING.md.
package journey

import (
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestBuyerSignsUpAndCanBuyButNotSell(t *testing.T) {
	world := testdata.NewWorld(t)

	challenge := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "0300 123 4567"})

	if challenge.Status != http.StatusAccepted {
		t.Fatalf("otp request returned %d: %v", challenge.Status, challenge.Body)
	}
	// The number is echoed back masked so the code-entry screen can confirm
	// which SIM it went to without disclosing it on a shared phone.
	if masked, _ := challenge.Body["masked_phone"].(string); masked != "+92 300 ••• ••67" {
		t.Errorf("masked_phone = %q, want %q", masked, "+92 300 ••• ••67")
	}
	if _, present := challenge.Body["dev_code"]; present {
		t.Error("the OTP came back in the response with echoing switched off")
	}

	verified := world.Do(http.MethodPost, "/v1/auth/otp/verify", map[string]any{
		"challenge_id": challenge.Body["challenge_id"],
		"code":         world.Postbox.LatestFor(t, "+923001234567"),
	})

	if verified.Status != http.StatusOK {
		t.Fatalf("verify returned %d: %v", verified.Status, verified.Body)
	}
	if step := verified.Body["next_step"]; step != "choose_handle" {
		t.Errorf("next_step = %v, want choose_handle", step)
	}

	user := verified.Body["user"].(map[string]any)
	if user["handle"] != nil {
		t.Errorf("handle = %v before Stage 1.3, want null", user["handle"])
	}
	// Selling is a capability, not a user type: a fresh account has none.
	if user["seller"] != nil {
		t.Errorf("seller = %v on a fresh account, want null", user["seller"])
	}
	verification := user["verification"].(map[string]any)
	if verification["phone_verified"] != true {
		t.Error("phone_verified is false immediately after OTP verification")
	}
	if verification["cod_eligible"] != false || verification["payout_destination_set"] != false {
		t.Error("a fresh account claims a verification axis it has not earned")
	}
}

// The users row and its wallet are created in one transaction. Without the
// wallet, the first payout fails at the worst possible moment.
func TestSignupOpensAWalletInTheSameTransaction(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03001234567", "sana")

	wallets := world.Count(`
		select count(*) from ledger_accounts la
		join users u on u.id = la.owner_user_id
		where u.phone = $1 and la.kind = 'user_wallet'`, "+923001234567")

	if wallets != 1 {
		t.Errorf("account has %d wallets, want exactly 1", wallets)
	}
}

// §4.3 caps accounts at one per phone number, and §1.1 says an existing number
// routes to login rather than erroring.
func TestASecondSignupOnOneNumberIsALogin(t *testing.T) {
	world := testdata.NewWorld(t)
	first := world.SignsUp("03001234567", "sana")
	firstID := first.Body["id"]

	// Past the resend cooldown, as a returning user would be.
	world.Clock.Advance(2 * time.Minute)
	second := world.SignsUp("+92 300 123 4567", "")

	if second.Status != http.StatusOK {
		t.Fatalf("returning user got %d: %v", second.Status, second.Body)
	}
	if step := second.Body["next_step"]; step != "ready" {
		t.Errorf("next_step = %v for a returning user, want ready", step)
	}
	user := second.Body["user"].(map[string]any)
	if user["id"] != firstID {
		t.Errorf("logged into account %v, want the original %v", user["id"], firstID)
	}
	if user["handle"] != "sana" {
		t.Errorf("handle = %v, want the handle chosen the first time", user["handle"])
	}
}

// Every spelling of one SIM must reach the same account, or "one account per
// number" is enforced only against people who type it the same way twice.
func TestEveryPhoneFormatReachesOneAccount(t *testing.T) {
	world := testdata.NewWorld(t)
	created := world.SignsUp("03009998877", "sana")
	wanted := created.Body["id"]

	for _, spelling := range []string{"+923009998877", "0092 300 999 8877", "0300-999-8877", "3009998877"} {
		t.Run(spelling, func(t *testing.T) {
			world.Clock.Advance(2 * time.Minute)

			result := world.SignsUp(spelling, "")

			user := result.Body["user"].(map[string]any)
			if user["id"] != wanted {
				t.Errorf("%q reached account %v, want %v", spelling, user["id"], wanted)
			}
		})
	}
}

func TestWrongCodeCostsAnAttemptAndThreeExhaustTheChallenge(t *testing.T) {
	world := testdata.NewWorld(t)
	challenge := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})
	challengeID := challenge.Body["challenge_id"]

	guess := func(code string) testdata.Response {
		return world.Do(http.MethodPost, "/v1/auth/otp/verify", map[string]any{
			"challenge_id": challengeID, "code": code,
		})
	}

	for attempt := 1; attempt <= 3; attempt++ {
		wrong := guess("000000")
		if wrong.Status != http.StatusUnprocessableEntity {
			t.Fatalf("attempt %d returned %d, want 422", attempt, wrong.Status)
		}
		if code := wrong.Problems()[0]["code"]; code != "code_incorrect" {
			t.Fatalf("attempt %d reported %v, want code_incorrect", attempt, code)
		}
	}

	// The fourth guess is refused before the code is even compared, and the
	// correct code no longer works — otherwise three attempts is decoration.
	exhausted := guess(world.Postbox.LatestFor(t, "+923001234567"))
	if exhausted.Status != http.StatusUnprocessableEntity {
		t.Fatalf("exhausted challenge returned %d, want 422", exhausted.Status)
	}
	if code := exhausted.Problems()[0]["code"]; code != "attempts_exhausted" {
		t.Errorf("reported %v, want attempts_exhausted", code)
	}
}

func TestAnExpiredCodeIsRefused(t *testing.T) {
	world := testdata.NewWorld(t)
	challenge := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})
	code := world.Postbox.LatestFor(t, "+923001234567")

	world.Clock.Advance(5*time.Minute + time.Second)

	expired := world.Do(http.MethodPost, "/v1/auth/otp/verify", map[string]any{
		"challenge_id": challenge.Body["challenge_id"], "code": code,
	})

	if expired.Status != http.StatusUnprocessableEntity {
		t.Fatalf("expired code returned %d, want 422", expired.Status)
	}
	if problem := expired.Problems()[0]["code"]; problem != "code_expired" {
		t.Errorf("reported %v, want code_expired", problem)
	}
}

// Replaying a correct code must not mint a second session.
func TestAReplayedCodeIsRefused(t *testing.T) {
	world := testdata.NewWorld(t)
	challenge := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})
	body := map[string]any{
		"challenge_id": challenge.Body["challenge_id"],
		"code":         world.Postbox.LatestFor(t, "+923001234567"),
	}

	if first := world.Do(http.MethodPost, "/v1/auth/otp/verify", body); first.Status != http.StatusOK {
		t.Fatalf("first verify returned %d: %v", first.Status, first.Body)
	}
	replay := world.Do(http.MethodPost, "/v1/auth/otp/verify", body)

	if replay.Status != http.StatusUnprocessableEntity {
		t.Fatalf("replay returned %d, want 422", replay.Status)
	}
	if problem := replay.Problems()[0]["code"]; problem != "code_already_used" {
		t.Errorf("reported %v, want code_already_used", problem)
	}
}

// Requesting a new code invalidates the previous one, so a resend narrows the
// live window instead of widening it.
func TestResendInvalidatesThePreviousCode(t *testing.T) {
	world := testdata.NewWorld(t)
	first := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})
	firstCode := world.Postbox.LatestFor(t, "+923001234567")

	world.Clock.Advance(61 * time.Second)
	world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})

	stale := world.Do(http.MethodPost, "/v1/auth/otp/verify", map[string]any{
		"challenge_id": first.Body["challenge_id"], "code": firstCode,
	})

	if stale.Status != http.StatusUnprocessableEntity {
		t.Fatalf("superseded code returned %d, want 422", stale.Status)
	}
	if problem := stale.Problems()[0]["code"]; problem != "code_already_used" {
		t.Errorf("reported %v, want code_already_used", problem)
	}
}

func TestResendIsRateLimited(t *testing.T) {
	world := testdata.NewWorld(t)
	world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})

	tooSoon := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})

	if tooSoon.Status != http.StatusTooManyRequests {
		t.Fatalf("immediate resend returned %d, want 429", tooSoon.Status)
	}
	if retry, _ := tooSoon.Body["retry_after_seconds"].(float64); retry <= 0 || retry > 61 {
		t.Errorf("retry_after_seconds = %v, want a value inside the one-minute cooldown", retry)
	}
	if world.Postbox.Count() != 1 {
		t.Errorf("%d codes were dispatched, want 1", world.Postbox.Count())
	}
}

// The cooldown is a read-then-write, so concurrency is the case that matters.
// Checked outside the transaction, five simultaneous requests all read "no live
// challenge", all pass, and the number gets five SMS in one second.
func TestConcurrentRequestsSendOneCode(t *testing.T) {
	world := testdata.NewWorld(t)

	const attempts = 5
	statuses := make([]int, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := world.DoAnonymously(http.MethodPost, "/v1/auth/otp/request",
				map[string]any{"phone": "03001234567"})
			statuses[i] = result.Status
		}()
	}
	wg.Wait()

	accepted := 0
	for _, status := range statuses {
		if status == http.StatusAccepted {
			accepted++
		}
	}
	if accepted != 1 {
		t.Errorf("%d of %d concurrent requests were accepted, want exactly 1", accepted, attempts)
	}
	if world.Postbox.Count() != 1 {
		t.Errorf("%d codes were dispatched, want 1", world.Postbox.Count())
	}

	// And exactly one challenge is live, so there is no second code that would
	// still verify.
	live := world.Count(
		`select count(*) from otp_challenges where phone = $1 and consumed_at is null`,
		"+923001234567")
	if live != 1 {
		t.Errorf("%d live challenges, want 1", live)
	}
}

// The per-number limit is what protects someone whose number is being used as a
// free SMS target, so it must bite even when the cooldown is waited out.
func TestOneNumberCannotBeUsedAsAnSmsGateway(t *testing.T) {
	world := testdata.NewWorld(t)

	var lastStatus int
	for request := 0; request < 6; request++ {
		result := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": "03001234567"})
		lastStatus = result.Status
		world.Clock.Advance(61 * time.Second)
	}

	if lastStatus != http.StatusTooManyRequests {
		t.Errorf("the sixth request in one window returned %d, want 429", lastStatus)
	}
}

func TestRubbishPhoneNumbersAreRefusedWithAFieldProblem(t *testing.T) {
	world := testdata.NewWorld(t)

	for _, phone := range []string{"", "hello", "0421234567", "+919812345678", "030012345"} {
		t.Run(phone, func(t *testing.T) {
			result := world.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": phone})

			if result.Status != http.StatusUnprocessableEntity {
				t.Fatalf("returned %d, want 422", result.Status)
			}
			if fields := result.ProblemFields(); !slices.Contains(fields, "phone") {
				t.Errorf("problems on %v, want one on phone", fields)
			}
		})
	}
}

// Two verifications landing at once on one number must produce one account. The
// unique constraint decides; the loser adopts the winner's account rather than
// failing a caller who did nothing wrong.
func TestConcurrentSignupsOnOneNumberProduceOneAccount(t *testing.T) {
	world := testdata.NewWorld(t)

	// Two live challenges cannot be produced through the API — issuing one
	// retires the last — so they are inserted directly to set the race up.
	first := world.IssueRawChallenge("+923001234567", "111111")
	second := world.IssueRawChallenge("+923001234567", "222222")

	type outcome struct {
		status int
		userID any
	}
	results := make([]outcome, 2)
	var wg sync.WaitGroup
	for i, challenge := range []struct {
		id   string
		code string
	}{{first, "111111"}, {second, "222222"}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// A separate session per goroutine: sharing one cookie jar across
			// concurrent sign-ins would be the test racing itself.
			response := world.DoAnonymously(http.MethodPost, "/v1/auth/otp/verify", map[string]any{
				"challenge_id": challenge.id, "code": challenge.code,
			})
			results[i] = outcome{status: response.Status}
			if user, ok := response.Body["user"].(map[string]any); ok {
				results[i].userID = user["id"]
			}
		}()
	}
	wg.Wait()

	for i, result := range results {
		if result.status != http.StatusOK {
			t.Fatalf("verification %d returned %d, want both to succeed", i, result.status)
		}
	}
	if results[0].userID != results[1].userID {
		t.Errorf("two accounts were created: %v and %v", results[0].userID, results[1].userID)
	}

	accounts := world.Count(`select count(*) from users where phone = $1`, "+923001234567")

	if accounts != 1 {
		t.Errorf("%d accounts exist for one number, want 1", accounts)
	}
}
