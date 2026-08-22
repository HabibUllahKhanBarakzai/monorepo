// Package testdata builds the world a journey test runs against.
//
// A journey drives the real stack: the real HTTP router, the real domain
// package, the real Postgres schema. Only three things are substituted, and each
// for a reason a test cannot work around — the clock (escrow and expiry rules
// are time-driven), the SMS partner (there is nowhere to read a real SMS), and
// the code generator (so an assertion can name the code it typed).
//
// Go's tooling excludes a directory called testdata from ./... patterns, which
// is why this support code lives here and is imported by path.
package testdata

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/config"
	"github.com/prelovedpk/preloved/apps/api/internal/httpapi"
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
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/review"
)

const defaultTestDatabaseURL = "postgres://preloved:preloved@localhost:5433/preloved_test?sslmode=disable"

// SentCode is one dispatched OTP, captured instead of sent.
type SentCode struct {
	Phone  string
	Code   string
	Locale string
}

// Postbox stands in for the SMS partner. Journey tests read the code out of it
// the way a person reads it off a phone.
type Postbox struct {
	mu   sync.Mutex
	sent []SentCode
}

func (p *Postbox) DispatchOtp(_ context.Context, phone, code, locale string, _ time.Duration) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sent = append(p.sent, SentCode{Phone: phone, Code: code, Locale: locale})
	return nil
}

// LatestFor returns the most recent code sent to a number.
func (p *Postbox) LatestFor(t *testing.T, phone string) string {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := len(p.sent) - 1; i >= 0; i-- {
		if p.sent[i].Phone == phone {
			return p.sent[i].Code
		}
	}
	t.Fatalf("no code was sent to %s", phone)
	return ""
}

func (p *Postbox) Count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.sent)
}

// World is one isolated run of the whole system.
type World struct {
	T             *testing.T
	Clock         *clock.Fixed
	DB            *pg.DB
	Accounts      *account.Service
	Listings      *listing.Service
	Orders        *order.Service
	Offers        *negotiation.Service
	Notifications *notification.Service
	Model         *ModelServer
	Postbox       *Postbox

	server *httptest.Server
	client *http.Client

	// sqlDB is for assertions about rows the API does not expose — that a wallet
	// exists, that exactly one account was created. Never for arranging state
	// that the API could arrange itself.
	sqlDB *sql.DB
}

var (
	migrateOnce sync.Once
	migrateErr  error
)

// NewWorld starts the stack against a truncated database.
//
// It skips rather than fails when Postgres is unreachable, so that `go test
// ./...` on a laptop without `make up` reports the unit floor honestly instead
// of drowning it in connection errors.
func NewWorld(t *testing.T) *World {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = defaultTestDatabaseURL
	}

	migrateOnce.Do(func() { migrateErr = prepareDatabase(url) })
	if migrateErr != nil {
		t.Skipf("journey tests need Postgres (run `make up`): %v", migrateErr)
	}

	ctx := context.Background()
	db, err := pg.Open(ctx, url, url)
	if err != nil {
		t.Skipf("journey tests need Postgres (run `make up`): %v", err)
	}
	t.Cleanup(db.Close)

	if err := truncate(ctx, url); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	// Frozen at the current hour rather than at a hard-coded date. Two things
	// outside the injected clock still read wall time — Postgres `default now()`
	// and the cookie jar's expiry check — so a clock pinned to a fixed date
	// eventually drifts into the past and sessions start arriving expired.
	// Freezing keeps every test deterministic; anchoring keeps it consistent
	// with the two clocks a test cannot inject into.
	fixed := clock.At(time.Now().UTC().Truncate(time.Hour))
	postbox := &Postbox{}

	accounts := account.NewService(
		db, fixed, postbox,
		[]byte("journey-test-pepper-0123456789abcdef"),
		account.DefaultLimits(),
		false,
	)
	objectStore, err := media.OpenLocalStore(t.TempDir(), "http://example.test/media")
	if err != nil {
		t.Fatalf("open test media store: %v", err)
	}
	mediaService := media.NewService(db, objectStore)
	listingService := listing.NewService(db, objectStore)
	moderationService := moderation.NewService(db, listingService, objectStore)
	model := openModelServer(t)
	extractor := listingintake.NewOpenAIExtractor(listingintake.OpenAIConfig{
		BaseURL: model.BaseURL(), APIKey: "journey-test", Model: "qwen-test",
		MaxConcurrency: 2, HTTPClient: model.server.Client(),
	})
	intakeService := listingintake.NewService(db, objectStore, extractor, fixed, 250*time.Millisecond)
	searchInterpreter := marketplacesearch.NewOpenAIInterpreter(marketplacesearch.OpenAIConfig{
		BaseURL: model.BaseURL(), APIKey: "journey-test", Model: "qwen-test",
		MaxConcurrency: 2, HTTPClient: model.server.Client(),
	})
	searchService := marketplacesearch.NewService(listingService, searchInterpreter, 250*time.Millisecond)
	hub := notification.NewHub()
	notificationService := notification.NewService(db, hub)
	orderService := order.NewService(db, fixed, order.NewDemoProvider("http://example.test"), notificationService)
	paymentTrackingService := paymenttracking.NewService(db, fixed, notificationService)
	reviewService := review.NewService(db, fixed, notificationService)
	negotiationService := negotiation.NewService(db, fixed, notificationService)
	payoutDestinations := payoutdestination.NewService(db)

	cfg := config.Config{Environment: config.Development, WebOrigin: "http://localhost:3000"}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := httptest.NewServer(httpapi.NewServer(accounts, listingService, intakeService, searchService, mediaService, moderationService, negotiationService, notificationService, orderService, paymentTrackingService, reviewService, payoutDestinations, log, cfg).Routes())
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}

	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open assertion connection: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	return &World{
		T:             t,
		Clock:         fixed,
		DB:            db,
		Accounts:      accounts,
		Listings:      listingService,
		Orders:        orderService,
		Offers:        negotiationService,
		Notifications: notificationService,
		Model:         model,
		Postbox:       postbox,
		server:        server,
		client:        &http.Client{Jar: jar},
		sqlDB:         sqlDB,
	}
}

// Count runs a scalar count query, for asserting on rows the API does not
// expose.
func (w *World) Count(query string, args ...any) int {
	w.T.Helper()
	var count int
	if err := w.sqlDB.QueryRow(query, args...).Scan(&count); err != nil {
		w.T.Fatalf("count: %v", err)
	}
	return count
}

// IssueRawChallenge plants a live OTP challenge with a known code, bypassing the
// API. It exists for exactly one journey: two verifications racing on one
// number, which the API refuses to set up because issuing a code retires the
// previous one.
func (w *World) IssueRawChallenge(phone, code string) string {
	w.T.Helper()

	var id string
	now := w.Clock.Now()
	err := w.sqlDB.QueryRow(`
		insert into otp_challenges (phone, code_hash, expires_at, resend_available_at, attempts_remaining)
		values ($1, $2, $3, $4, 3)
		returning id`,
		phone,
		w.Accounts.SealCode(account.Phone(phone), code),
		now.Add(5*time.Minute),
		now.Add(time.Minute),
	).Scan(&id)
	if err != nil {
		w.T.Fatalf("plant challenge: %v", err)
	}
	return id
}

func prepareDatabase(url string) error {
	if err := ensureDatabaseExists(url); err != nil {
		return err
	}

	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	if err := sqlDB.Ping(); err != nil {
		return err
	}
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(sqlDB, migrationsDir())
}

// ensureDatabaseExists creates the test database from the maintenance database
// if it is missing, so a fresh clone needs `make up` and nothing else.
func ensureDatabaseExists(url string) error {
	name, adminURL, err := splitDatabaseName(url)
	if err != nil {
		return err
	}

	admin, err := sql.Open("pgx", adminURL)
	if err != nil {
		return err
	}
	defer func() { _ = admin.Close() }()

	if err := admin.Ping(); err != nil {
		return err
	}

	var exists bool
	if err := admin.QueryRow("select exists (select 1 from pg_database where datname = $1)", name).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	// The name comes from our own URL constant or the developer's environment,
	// and CREATE DATABASE does not accept a placeholder here.
	_, err = admin.Exec(fmt.Sprintf("create database %q", name))
	return err
}

func splitDatabaseName(url string) (name, adminURL string, err error) {
	slash := strings.LastIndex(url, "/")
	if slash < 0 {
		return "", "", fmt.Errorf("cannot read a database name out of %q", url)
	}
	rest := url[slash+1:]
	query := ""
	if q := strings.Index(rest, "?"); q >= 0 {
		name, query = rest[:q], rest[q:]
	} else {
		name = rest
	}
	return name, url[:slash+1] + "postgres" + query, nil
}

func migrationsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "migrations")
}

// truncate empties every table signup writes to. reserved_handles is left alone:
// it is seeded by the migration and is reference data, not test state.
func truncate(ctx context.Context, url string) error {
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	_, err = sqlDB.ExecContext(ctx, `
		truncate sessions, otp_challenges, cnic_verifications, payout_destinations,
		         ledger_accounts, sellers, users, rate_limit_counters
		restart identity cascade`)
	return err
}

var _ = stdlib.GetDefaultDriver // keeps the pgx database/sql driver registered

// --- driving the API ------------------------------------------------------------

// Response is a decoded HTTP reply, kept as raw JSON so a test can assert on the
// wire shape rather than on a Go type that might paper over a missing field.
type Response struct {
	Status int
	Body   map[string]any
}

// Problems returns the field problems from an RFC 7807 body.
func (r Response) Problems() []map[string]any {
	raw, ok := r.Body["problems"].([]any)
	if !ok {
		return nil
	}
	problems := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if p, ok := item.(map[string]any); ok {
			problems = append(problems, p)
		}
	}
	return problems
}

// ProblemFields lists which fields were reported, for asserting that all of them
// came back at once.
func (r Response) ProblemFields() []string {
	fields := make([]string, 0)
	for _, p := range r.Problems() {
		if field, ok := p["field"].(string); ok {
			fields = append(fields, field)
		}
	}
	return fields
}

// Do drives the API as the signed-in caller, carrying the session cookie.
func (w *World) Do(method, path string, body any) Response {
	w.T.Helper()
	return w.send(w.client, method, path, body)
}

// DoAnonymously drives the API with a fresh, cookie-less client. Concurrent
// sign-ins need one session each; sharing a jar would be the test racing itself.
func (w *World) DoAnonymously(method, path string, body any) Response {
	w.T.Helper()
	return w.send(&http.Client{}, method, path, body)
}

// CurrentSessionToken captures one actor's authenticated browser session so a
// journey can switch between independent people without requesting fresh OTPs.
func (w *World) CurrentSessionToken() string {
	w.T.Helper()
	base, err := url.Parse(w.server.URL)
	if err != nil {
		w.T.Fatalf("parse test server URL: %v", err)
	}
	for _, cookie := range w.client.Jar.Cookies(base) {
		if cookie.Name == httpapi.SessionCookie {
			return cookie.Value
		}
	}
	w.T.Fatal("current browser has no session cookie")
	return ""
}

// UseSessionToken changes the API driver to another already-authenticated actor.
func (w *World) UseSessionToken(token string) {
	w.T.Helper()
	base, err := url.Parse(w.server.URL)
	if err != nil {
		w.T.Fatalf("parse test server URL: %v", err)
	}
	w.client.Jar.SetCookies(base, []*http.Cookie{{Name: httpapi.SessionCookie, Value: token, Path: "/"}})
}

// UploadImage drives the real multipart media boundary as the signed-in seller.
func (w *World) UploadImage(filename string, content []byte) Response {
	w.T.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		w.T.Fatalf("create upload part: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		w.T.Fatalf("write upload: %v", err)
	}
	if err := writer.Close(); err != nil {
		w.T.Fatalf("close upload: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, w.server.URL+"/v1/media", &body)
	if err != nil {
		w.T.Fatalf("build upload request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := w.client.Do(req)
	if err != nil {
		w.T.Fatalf("upload image: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	decoded := Response{Status: res.StatusCode}
	if err := json.NewDecoder(res.Body).Decode(&decoded.Body); err != nil {
		w.T.Fatalf("decode upload: %v", err)
	}
	return decoded
}

// SetListingStatus arranges moderation state that has no seller-facing endpoint.
func (w *World) SetListingStatus(id, status string) {
	w.T.Helper()
	if _, err := w.sqlDB.Exec(`update listings set status = $2 where id = $1`, id, status); err != nil {
		w.T.Fatalf("set listing status: %v", err)
	}
}

// PromoteCurrentUserToAdmin arranges staff authority, which is intentionally
// unavailable through the public API.
func (w *World) PromoteCurrentUserToAdmin() {
	w.T.Helper()
	response := w.Do(http.MethodGet, "/v1/me", nil)
	if response.Status != http.StatusOK {
		w.T.Fatalf("fetch current user before promotion: %d %v", response.Status, response.Body)
	}
	if _, err := w.sqlDB.Exec(`update users set staff_role = 'admin' where id = $1`, response.Body["id"]); err != nil {
		w.T.Fatalf("promote current user: %v", err)
	}
}

func (w *World) send(client *http.Client, method, path string, body any) Response {
	w.T.Helper()

	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			w.T.Fatalf("encode request: %v", err)
		}
		payload = strings.NewReader(string(encoded))
	}

	req, err := http.NewRequest(method, w.server.URL+path, payload)
	if err != nil {
		w.T.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := client.Do(req)
	if err != nil {
		w.T.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()

	decoded := Response{Status: res.StatusCode}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		w.T.Fatalf("read response: %v", err)
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &decoded.Body); err != nil {
			w.T.Fatalf("%s %s returned %d with a non-JSON body: %s", method, path, res.StatusCode, raw)
		}
	}
	return decoded
}

// SignsUp runs Stage 1 end to end and returns the account's handle.
func (w *World) SignsUp(phone, handle string) Response {
	w.T.Helper()

	challenge := w.Do(http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone": phone})
	if challenge.Status != http.StatusAccepted {
		w.T.Fatalf("otp request returned %d: %v", challenge.Status, challenge.Body)
	}

	normalised := w.Postbox.sent[len(w.Postbox.sent)-1].Phone
	verified := w.Do(http.MethodPost, "/v1/auth/otp/verify", map[string]any{
		"challenge_id": challenge.Body["challenge_id"],
		"code":         w.Postbox.LatestFor(w.T, normalised),
	})
	if verified.Status != http.StatusOK {
		w.T.Fatalf("otp verify returned %d: %v", verified.Status, verified.Body)
	}
	if handle == "" {
		return verified
	}

	completed := w.Do(http.MethodPatch, "/v1/me", map[string]any{"handle": handle, "locale": "en"})
	if completed.Status != http.StatusOK {
		w.T.Fatalf("profile completion returned %d: %v", completed.Status, completed.Body)
	}
	return completed
}

// SoloRegistration is a valid Stage 2b body, ready to be mutated by a test that
// wants exactly one thing wrong with it.
func SoloRegistration() map[string]any {
	return map[string]any{
		"kind": "solo",
		"city": "lahore",
		"terms": map[string]any{
			"replica_policy":       true,
			"condition_disclosure": true,
			"on_platform_dealing":  true,
		},
	}
}

// BoutiqueRegistration is a valid Stage 2c body.
func BoutiqueRegistration(name, slug string) map[string]any {
	registration := SoloRegistration()
	registration["kind"] = "boutique"
	registration["fbr_status"] = "filer"
	registration["storefront"] = map[string]any{"name": name, "slug": slug}
	return registration
}

// BankDestination is a valid bank payout destination, ready to be mutated by a
// test that wants exactly one thing wrong with it. The IBAN is checksum-valid.
func BankDestination() map[string]any {
	return map[string]any{
		"kind":                "bank",
		"account_holder_name": "Sana Riaz",
		"account_identifier":  "PK36SCBL0000001123456702",
		"bank_name":           "Standard Chartered",
	}
}

// WalletDestination is a valid JazzCash destination.
func WalletDestination() map[string]any {
	return map[string]any{
		"kind":                "jazzcash",
		"account_holder_name": "Sana Riaz",
		"account_identifier":  "0300 1234567",
	}
}
