# Claude Code handoff — Preloved marketplace

Last updated: 2026-08-22 (Asia/Karachi), after payout readiness shipped

## Read this first

Continue the existing implementation in this repository. Do not start over, do
not reset the worktree, and do not delete unfamiliar changes. Almost all product
work after the original skeleton is currently modified or untracked relative to
`main`; those files are the application, not disposable experiments.

The user wants the remaining marketplace features implemented. Their explicit
constraints are:

- Seller payouts are manual for now. Preloved records balances, payout requests,
  destinations, operations decisions, and transfer references; it must not call a
  bank, wallet, or payout provider.
- CNIC verification is out of scope. Phone verification is the only identity axis
  a payout depends on. Do not reintroduce CNIC submission or review without the
  user asking for it.
- Do not spend time on sign-in now. Existing development OTP/session support may
  remain, but a new sign-in experience is out of scope.
- Do not claim completion based only on frontend tests or Playwright. Exercise the
  real Go HTTP/domain/PostgreSQL flow with journey tests.
- When a backend or journey failure appears, fix it and rerun until green.
- Preserve the separate internal operations application in `apps/operations`.
- Keep buyer/seller UI in `apps/web`; do not put the operations portal back under
  the customer app.
- Payment credentials never enter Preloved. Hosted checkout is represented by the
  development provider simulator; production must remain provider-boundary safe.

**Payout readiness is now implemented and verified.** Its scope changed during
implementation: the user decided that CNIC verification is not required, and that
the phone verification established at signup is identity enough for MVP. A payout
is therefore gated on one thing — a validated payout destination — plus available
earnings. Everything about private CNIC document storage and manual CNIC review
below is retained only as history; none of it was built.

## Repository and local services

- Repository: `/Users/habib/preloved/monorepo`
- Branch: `main`, with a very large dirty worktree
- Go API: `apps/api`
- Buyer/seller Next.js app: `apps/web`, normally `http://localhost:3000`
- Internal React/TypeScript operations app: `apps/operations`, normally
  `http://localhost:3100`
- PostgreSQL: `localhost:5433`
  - app DB: `preloved`
  - journey DB: `preloved_test`
  - default URL:
    `postgres://preloved:preloved@localhost:5433/preloved?sslmode=disable`
- Redis: `localhost:6380`
- Ollama OpenAI-compatible endpoint: `http://localhost:11434/v1`
- Current configured development model: `qwen3-vl:4b-instruct`

At handoff time the listeners were:

- API PID `54536` on port 8080
- web PID `25425` on port 3000
- operations PID `21093` on port 3100

PIDs are only observations and may become stale. Resolve listeners again with
`lsof -nP -iTCP:<port> -sTCP:LISTEN` before stopping anything.

The running API was compiled **before** the unfinished payout-readiness edits. It
is healthy and uses database migration version 15. The current source tree does
not compile until the partial draft is completed or repaired. Do not apply
migration 16 to the development database until its schema and code are reviewed
and its journeys pass.

## Critical worktree warning

`git status --short` currently shows a large mixture of modified, deleted, and
untracked files. In particular, the old standalone Python AI service under
`apps/ai` is deleted because listing intake/search model calls were moved behind
the Go API. Do not restore it automatically.

Never run any of the following as a cleanup step:

- `git reset --hard`
- `git checkout -- .`
- broad `git clean`
- deletion of untracked `apps/api/internal/*`, `apps/operations`, or new web routes

Inspect and preserve unrelated user changes. Use focused patches.

## Architecture in the current implementation

### Backend

- Go owns canonical rules, validation, transitions, and model orchestration.
- PostgreSQL is the source of truth.
- SQL is in `apps/api/queries`; generated sqlc code is under
  `apps/api/internal/store`.
- Migrations currently run through `00015_cod_seller_defaults.sql`.
- Thin HTTP handlers live in `apps/api/internal/httpapi`.
- Capability packages include:
  - `listingintake`
  - `marketplacesearch`
  - `moderation`
  - `negotiation`
  - `notification`
  - `order`
  - `paymenttracking`
  - `review`
- Journey tests use real HTTP handlers and real PostgreSQL through
  `apps/api/testdata.World`.

### Buyer/seller frontend

- Next.js App Router in `apps/web`.
- API calls are server-only and return typed `Result<T>` values from
  `apps/web/src/lib/preloved/client.server.ts`.
- Types are aliases of the generated OpenAPI contract in
  `apps/web/src/lib/api/schema.ts`.
- Business decisions at form/action boundaries should be pure `plan*` functions
  with behavior tests.
- Keep server components as the default; use client components only for state or
  browser APIs.

### Operations frontend

- Independent Vite React/TypeScript SPA in `apps/operations`.
- Its API types are generated from `apps/api/openapi.yaml`.
- Operations currently covers listing moderation, order operations/disputes,
  manual payout/refund recording, and review moderation.

## Completed and verified capabilities

The following were implemented before the unfinished payout-readiness draft.

### Listing and discovery

- Seller onboarding for solo/boutique sellers
- Manual and AI-assisted listing entry toggle
- Durable, resumable model-assisted listing intake owned by Go
- Deterministic normalization/validation around model answers
- Manual form no longer shown underneath the chat by default
- Chat avoids confusing manual-form checkboxes
- Listing drafts persist across refresh
- Price words and condition phrases are normalized
- Values already supplied in a description are used rather than repeatedly asked
- Optional/unknown answers are not forced
- Listing title generation/normalization fixes
- Image upload does not trigger image analysis in the intake path
- Seller submits a listing for staff review
- Operations approval/rejection flow
- Approved public listings and public item pages
- Marketplace search and filters, including model-assisted interpretation
- Public seller profiles and reputation summaries

### Offers and notifications

- Buyer/seller offer conversations
- Counter, accept, reject, withdraw, expiry, stale-action protection
- Accepted price is authoritative at checkout
- Competing offers close after purchase
- Durable notifications
- SSE live notification stream; no polling

### Checkout and orders

- Hosted provider boundary; no card or wallet credentials accepted by Preloved
- Development hosted-payment simulator
- Idempotent order creation and abandoned checkout expiry
- Buyer/seller order pages
- Seller fulfilment plans: drop-off, courier pickup, self-ship
- Operations transit and delivery transitions
- Buyer delivery acceptance
- 48-hour inspection window
- Protected disputes and operations resolution
- Manual buyer refund tracking
- Manual seller earnings and payout records

### COD

- Buyer COD unlock after a completed prepaid order
- Buyer trust ceilings
- Seller COD policy and ceiling
- Per-listing COD opt-out
- Accepted-offer price respected by COD eligibility
- Shipping fee paid in advance; item plus protection due at delivery
- `cod_confirmed` order state
- Operations must record courier cash collection before delivery
- Seller earning is created only after COD collection
- Return-to-origin state and inventory restoration
- Buyer, seller, and operations COD details

### Reviews

- One verified review per completed order
- Optional buyer anonymity
- Seller reputation and rating histogram
- Operations hide/restore moderation
- Review notification to seller

## Last fully verified checkpoint

Immediately before starting payout readiness, all of the following passed:

- Full uncached Go suite against local PostgreSQL:
  `GOCACHE=/tmp/preloved-go-cache go test -count=1 ./...`
- Go vet:
  `GOCACHE=/tmp/preloved-go-cache go vet ./...`
- Web verification: 13 files, 100 tests
  `cd apps/web && pnpm verify`
- Web production build:
  `cd apps/web && pnpm build`
- Operations verification: 5 files, 13 tests, plus production build
  `cd apps/operations && pnpm verify`
- API database migrated to version 15 and `/healthz` returned
  `{"status":"ok"}`

The COD PostgreSQL journey specifically covered:

1. COD rejected before prepaid history.
2. Prepaid order completed and COD eligibility unlocked.
3. Shipping advance confirmed.
4. Seller fulfilment planned.
5. Premature delivery rejected before collection.
6. Operations collection reference recorded.
7. Held seller earning created only after collection.
8. Delivery succeeded.
9. A separate COD order was returned to origin.
10. Inventory was restored and listing republished.

These are historical results for the checkpoint. They do **not** prove the
current partially edited source is green.

## Payout readiness — shipped

Manual payout readiness is implemented, journey-tested against PostgreSQL, and
exercised through the browser. Migration 16 is applied to `preloved_test` and to
the development `preloved` database, and the API has been restarted on it.

### Scope decision: no CNIC

The original plan for this slice included private CNIC document submission,
manual staff review, audited document reads, and post-decision deletion. **The
user cancelled that**: phone verification established at signup is identity
enough for MVP. There is no CNIC endpoint, no CNIC table, no private document
store wired into the running service, and no CNIC copy left in the seller
onboarding screens.

What that leaves is the axis that actually blocks money moving: Preloved has to
know where to send it.

`docs/SIGNUP.md` still describes CNIC verification as a planned axis. That
document is the product intent, not the current build. Treat this section as
authoritative for what exists.

### What a payout now requires

1. The seller has available earnings (unchanged: escrow releases at
   `delivered + 48h`).
2. The seller has a payout destination.

Both are checked inside the same transaction that inserts the payout, after
`LockSellerPayments`, so two concurrent requests cannot both pass.

### Payout destinations

`payout_destinations` holds one row per seller: `bank`, `jazzcash`, or
`easypaisa`, an account-holder name, the full account identifier, a masked
identifier for ordinary display, and a bank name required only for bank rows.

Validation is in Go (`internal/payoutdestination/destination.go`), not only in
the browser:

- Bank destinations require a Pakistani IBAN, checked for shape *and* the ISO
  13616 mod-97 checksum. A transposed digit keeps the shape and breaks the
  checksum, and a transposed digit is money sent to a stranger.
- Wallet destinations normalise through `account.NormalisePhone` to E.164.
- A wallet destination carrying a bank name is refused rather than ignored.
- Every problem is reported at once, keyed by the same field names the form uses.

Masking: `PK36SCBL0000001123456702` renders as `PK36 •••• 6702`;
`+923001234567` renders as `+92 300 ••• ••67`, reusing `Phone.Masked`.

### The destination snapshot

`seller_payouts` carries five `destination_*` columns, `NOT NULL` after a legacy
backfill. `InsertSellerPayout` copies the destination onto the payout row at
request time. This is the load-bearing rule of the whole slice: a seller who
edits their destination after requesting a payout must not be able to redirect a
transfer operations is already holding in its queue. Journey-tested both ways —
the requested payout keeps the old destination, and the *next* request uses the
new one.

Legacy payout rows predating destinations are backfilled as
`legacy-<uuid>` and flagged in the operations UI rather than presented as an
account number to transfer to.

### Who sees the full account identifier

Exactly two places, and no others:

- `GET /v1/me/payout-destination` — the owner reading their own.
- The operations payout queue, which cannot make a manual transfer without it.

Seller-facing payout reads carry `destination_masked_identifier` only. The
HTTP layer enforces this with two representations: `payoutBody` (masked) and
`maintenancePayoutBody` (adds holder and full identifier), so the split is a
compile-time fact rather than a convention.

### API surface added

Seller:

- `GET /v1/me/payout-readiness` — independent axes plus every current blocker
- `GET /v1/me/payout-destination` — the owner's own, including the full identifier
- `PUT /v1/me/payout-destination` — set or replace; returns the masked view
- `POST /v1/me/seller/payouts` — now refuses with
  `problems/payout-destination-missing` before checking the balance

Operations: `GET /v1/maintenance/payments` and
`POST /v1/maintenance/payouts/{payoutID}` are unchanged in shape but now return
`MaintenanceSellerPayout` with the snapshot.

### Where the code lives

- `apps/api/migrations/00016_payout_readiness.sql` — reviewed, tightened, and
  verified to roll back and reapply cleanly
- `apps/api/queries/payouts.sql` — destination upsert, fetch, readiness
- `apps/api/queries/payments.sql` — `FetchSellerPayoutGate`, snapshot insert
- `apps/api/internal/payoutdestination/` — types, normalisation, service
- `apps/api/internal/httpapi/payoutdestination.go` — thin handlers, wire types
- `apps/api/internal/paymenttracking/` — gating and snapshot in `RequestPayout`
- `apps/api/journey/payout_test.go` — eight PostgreSQL journeys
- `apps/web/src/lib/payment/` — `planners.ts`, `registry.ts`, `action-state.ts`
- `apps/web/src/app/listings/payouts/` — readiness panel and destination form
- `apps/operations/src/payments/` — `planPayoutTransfer` and the snapshot panel
- `apps/e2e/specs/payout.spec.ts`, `apps/e2e/specs/operations/payments.spec.ts`

### Three stale or broken things this work uncovered

1. **The payout request form never worked in a browser.** `IDLE_PAYOUT_STATE`
   was exported from a `"use server"` module, which Next refuses at runtime
   ("A 'use server' file can only export async functions"). Every submit hit the
   error boundary. Unit tests could not see it because the constant imports
   fine; only a browser could. Fixed by moving the state to
   `src/lib/payment/action-state.ts`, matching the existing `checkout` and
   `signup` convention.
2. **`apps/e2e/specs/listing.spec.ts` was stale.** It clicked "Submit for review"
   once and expected the listing to be submitted, but the UI opens a final-check
   dialog whose confirm button is the one that submits. The spec now clicks
   through the dialog.
3. **`apps/e2e/specs/signup.spec.ts` could never pass on the `android` project.**
   It asserted the `@handle` chip was visible after signup, but that chip is
   `hidden md:block` — invisible at the Pixel 7 width, which is the device the
   testing doc says matters most. The spec now asserts the signed-in navigation,
   which is true on every viewport, and asserts the handle is rendered rather
   than on screen.

### Loose end left deliberately

The previous commit already contained groundwork for private CNIC storage that is
now unused: `media.UploadVerificationImage`, `OpenVerificationImage`,
`DeleteVerificationImage`, the `Open` method on `ObjectStore`, and the
`VERIFICATION_*` settings in `internal/config`. None of it is wired into
`cmd/api` and nothing calls it.

It was left in place rather than deleted, because it is committed code that
predates this change and the user cancelled the feature rather than the
groundwork. If CNIC verification stays cancelled, deleting it is a small,
self-contained cleanup. `media.ErrNotFound` and the `MarkMediaAssetDeleted` query
were added to make that code compile and are mapped at the HTTP boundary, so the
package is at least honest today.

### Journeys covering this slice

`apps/api/journey/payout_test.go`, all against real HTTP and real PostgreSQL:

1. Available earnings with no destination cannot request a payout; readiness
   reports the blocker and the seller read is masked.
2. Editing a destination cannot redirect an already-requested payout; the next
   request follows the new one.
3. A failed payout releases the amount and requires an operations note;
   mark-paid requires a reference; a repeated decision is refused.
4. Destination validation happens at the API boundary, with every problem at
   once, and the owner has exactly one route to their own full identifier.
5. A buyer cannot reach readiness or set a destination; anonymous is 401.
6. One seller cannot read another's destination.
7. Setting a destination updates the account verification axis.
8. A paid payout records its manual reference and notifies the seller.

## Verification commands

Run formatting/code generation before interpreting compile failures:

```sh
cd /Users/habib/preloved/monorepo
make api-generate
make contracts
cd apps/operations && pnpm contract
```

Focused backend iteration:

```sh
cd /Users/habib/preloved/monorepo/apps/api
GOCACHE=/tmp/preloved-go-cache go test ./internal/payoutdestination ./internal/paymenttracking ./internal/httpapi
```

Real journeys need permission to connect to local PostgreSQL under a restricted
agent sandbox:

```sh
cd /Users/habib/preloved/monorepo/apps/api
GOCACHE=/tmp/preloved-go-cache go test -count=1 -v ./journey -run 'Payout|Destination'
GOCACHE=/tmp/preloved-go-cache go test -count=1 ./...
GOCACHE=/tmp/preloved-go-cache go vet ./...
```

Frontend gates:

```sh
cd /Users/habib/preloved/monorepo/apps/web
pnpm verify
pnpm build

cd /Users/habib/preloved/monorepo/apps/operations
pnpm verify
```

`make contracts-check` compares the generated client against `HEAD`, so in this
large intentionally dirty worktree it reports the schema as “stale” whenever the
correct generated file differs from `HEAD`. Do not use that output alone as a
staleness signal; regenerate and inspect whether a second generation changes the
file.

Browser gates. Nothing is stubbed, so the whole stack has to be up first —
Postgres and Redis (`make up`), the API on :8080 with `OTP_ECHO=true`, the web
app on :3000 with `PRELOVED_SHOW_DEV_OTP=true`, and, for the `operations`
project, the internal app on :3100:

```sh
cd /Users/habib/preloved/monorepo/apps/e2e
pnpm exec playwright test --project=chromium      # buyer/seller journeys
pnpm exec playwright test --project=operations    # internal app, :3100
pnpm exec playwright test --retries=1             # everything, incl. Pixel 7
```

Note on flakiness: `specs/listing.spec.ts` drives the local Ollama model through
listing intake and waits up to 40s for a turn. Under load — for example while the
Go suite is running — `qwen3-vl:4b-instruct` can exceed that and the spec fails
on a timeout rather than on behaviour. It passes in isolation. Prefer one retry
over raising the budget; a 40s intake turn is already worse than the product
should ship.

Migration state, before and after applying to the app DB:

```sh
cd /Users/habib/preloved/monorepo/apps/api
goose -dir migrations postgres \
  'postgres://preloved:preloved@localhost:5433/preloved_test?sslmode=disable' status
```

Migration 16 has already been applied to both `preloved_test` and `preloved`, and
has been verified to roll back and reapply cleanly. After every gate is green,
restart the API through `make api-run` and verify `http://localhost:8080/healthz`.
Do not restart over a healthy API with a build that has not passed the gates.

## Remaining MVP audit after payout readiness

The product plan at `docs/PRODUCT_PLAN.md` defines MVP as auth, listings,
discovery, offers, protected checkout with gated COD, carrier labels/tracking,
payouts, reviews, disputes, seller profiles, WhatsApp notifications, and FBR
monthly statements.

Most core marketplace flows now exist. The clearest remaining slices after
payout readiness are:

### 1. Carrier operations without premature provider coupling

Current fulfilment records manual methods, tracking numbers, handover references,
and delivery events, but there is no contracted courier integration or generated
carrier label. Product documents explicitly defer real courier webhooks in the
current phase. Implement a manual/printable parcel label and operations-entered
courier assignment first unless the user supplies a provider contract.

Required minimum:

- printable label/QR or barcode backed by canonical order/handover reference
- no buyer street address exposed to seller
- operations-only courier address details
- manual tracking/provider reference
- idempotent dispatch/delivery events
- COD collection/RTO compatibility

### 2. WhatsApp delivery adapter/outbox

Durable in-app notifications and SSE already exist. A real WhatsApp provider does
not. Add an outbox and an injected adapter so development can log/fake delivery;
do not scatter direct provider calls inside order/offer services. Only integrate
a real external vendor after credentials/provider are selected.

### 3. FBR monthly statement export

No monthly FBR export exists. Implement an operations-only, deterministic export
from completed/refunded/COD/manual-payment records. Requirements and current law
must be revalidated before choosing exact production columns or tax calculations;
the repository product plan mentions STR-34/35/36 and distinct digital/COD
withholding. Keep calculations versioned and auditable rather than hard-coded in
UI.

### 4. Money/ledger completion audit

The original account migration creates ledger accounts, while current order
payments use `seller_earnings`, `seller_payouts`, and `buyer_refunds`. Before
calling money handling complete, verify whether every required movement is
represented in the double-entry ledger and whether the testing invariant “ledger
sums to zero” actually covers checkout, fees, refunds, COD collection, and
payouts. Do not assume the existence of ledger tables proves this.

### 5. Test-matrix gaps

`docs/TESTING.md` still names likely uncovered behavior, including payout gating,
duplicate CNIC, payout idempotency, batch isolation, off-platform contact leakage,
and partner failure/reordering. Audit test coverage requirement-by-requirement;
do not infer broad completion from the existing green suite.

Sign-in remains explicitly deferred by the user.

## Product and implementation principles to preserve

- Lead with the real backend rule; UI is a projection of canonical state.
- Money is integer paisa, never float.
- Payout/refund execution is manual but every decision/reference is durable.
- Side effects publish only after the database transaction commits.
- SSE is preferred over polling for live notifications.
- Model output is untrusted input. Give the model context, but normalize and
  validate accepted values deterministically at the Go boundary.
- Do not ask the same listing-intake question when the answer is already present.
- Unknown optional seller answers must be skippable.
- Keep AI and manual listing entry as separate modes, not stacked forms.
- Do not expose buyer shipping details to sellers.
- Do not expose CNIC images publicly or retain them after a decision.
- Preserve accepted offer authority and checkout idempotency.
- Add tests around behavior, not implementation details.

## State at this handoff

Everything below was green at the time of writing, in this order:

- `go build ./...`, `go vet ./...`, `gofmt -l .` clean
- `GOCACHE=/tmp/preloved-go-cache go test -count=1 ./...` — every package plus
  the PostgreSQL journeys
- `cd apps/web && pnpm verify` — 13 files, 108 tests — and `pnpm build`
- `cd apps/operations && pnpm verify` — 5 files, 16 tests — plus its build
- `apps/e2e`: the payout specs (8) and the operations specs (3) pass; the
  pre-existing signup, seller and listing specs still pass
- migration 16 applied to `preloved`; the API restarted on it and `/healthz`
  returns `{"status":"ok"}`

Do not report a future slice complete on unit tests alone. The payout form bug
described above compiled, type-checked, passed every unit test, and was broken
for every real user — only a browser found it.
