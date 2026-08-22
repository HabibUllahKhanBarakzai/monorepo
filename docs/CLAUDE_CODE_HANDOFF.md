# Claude Code handoff — Preloved marketplace

Last updated: 2026-08-22 (Asia/Karachi)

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

The most useful next task is to finish **manual payout readiness**: private CNIC
submission/review, a bank/JazzCash/Easypaisa destination, and enforcement that a
payout cannot be requested until both are ready. A partial draft is already in
the worktree; its exact state is documented below.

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

## Current unfinished payout-readiness draft

Work began on manual CNIC verification and payout destinations, then was paused
at the user's request. Treat all items in this section as unverified.

### Draft migration

`apps/api/migrations/00016_payout_readiness.sql` was added. It currently proposes:

- `payout_destinations`
  - `bank`, `jazzcash`, or `easypaisa`
  - account-holder name
  - full account identifier for operations
  - masked identifier for ordinary display
  - bank name required only for bank destinations
- `cnic_submissions`
  - states: submitted, under review, verified, rejected
  - structured rejection reason
  - HMAC-style fingerprint placeholder
  - last four digits
- `cnic_submission_documents`
  - front
  - back
  - held-card selfie
- `cnic_document_access_log`
- current submission reference on `cnic_verifications`
- payout destination snapshot columns on `seller_payouts`
- `verification` as a notification resource kind
- a legacy payout snapshot backfill so existing payout rows can satisfy the new
  snapshot constraint

The migration has **not** been applied to the development DB. Review it before
using it. Important questions to validate:

- Are all existing payout rows safely backfilled?
- Should destination snapshot columns be `NOT NULL` in addition to the check?
- Are state/timestamp invariants complete?
- Is resubmission rate limiting represented?
- Does duplicate-CNIC handling need a unique constraint, an explicit lookup, or
  both?
- Does rollback remain possible after real data exists?

### Draft private verification storage

Partial changes exist in:

- `apps/api/internal/config/config.go`
- `apps/api/internal/config/config_test.go`
- `apps/api/internal/media/store.go`
- `apps/api/internal/media/local.go`
- `apps/api/internal/media/service.go`
- `apps/api/queries/listings.sql`

Intended design:

- CNIC images use a distinct private storage root/bucket and credentials.
- The private store is never mounted under `/media` and has no public URL.
- Object-store adapters gain `Open` for authenticated staff reads.
- Verification image size limit is 12 MB.
- Media rows use `media_purpose='verification'`.
- Operations reads a document through an authenticated API that logs every view.
- Images are physically deleted immediately after a verification decision; only
  the decision, reviewer, timestamp, reason, HMAC fingerprint, and last four
  digits remain.

New draft environment settings:

- `VERIFICATION_STORAGE`
- `VERIFICATION_LOCAL_ROOT`
- `VERIFICATION_BUCKET`
- `VERIFICATION_PREFIX`
- `VERIFICATION_REGION`
- `VERIFICATION_ENDPOINT`
- `VERIFICATION_PATH_STYLE`

Production validation is intended to reject use of the same cloud bucket for
public listing media and CNIC documents.

### Known source-build failures right now

The following command was run after pausing:

```sh
cd apps/api
GOCACHE=/tmp/preloved-go-cache \
  go test ./internal/config ./internal/media ./internal/httpapi ./internal/paymenttracking
```

Observed failures:

1. `internal/media/service.go:146:27: undefined: pg.ErrNotFound`
   - `pg` has an `IsNotFound` helper, not an exported `ErrNotFound` sentinel.
   - Add a media-domain not-found error or return an appropriate existing domain
     error; map it deliberately at HTTP rather than inventing a database sentinel.
2. `q.MarkMediaAssetDeleted undefined`
   - `MarkMediaAssetDeleted` was added to `apps/api/queries/listings.sql`, but sqlc
     was not regenerated after that edit.
   - Run `make api-generate`, then address any additional compile errors.

Expect further compile errors after those two are fixed because private storage
has not yet been wired into `cmd/api`, journey `testdata.World`, handlers, or
contracts.

No seller CNIC endpoints, staff CNIC endpoints, payout-destination endpoints,
OpenAPI schemas, seller UI, operations UI, or journeys have been implemented yet.

## Required payout-readiness behavior

Use `docs/SIGNUP.md` (especially “Verification — four independent axes” and
“CNIC verification — manual at MVP”) and `docs/TESTING.md` as authoritative.

### Seller flow

1. Seller sees independent readiness axes:
   - phone verified
   - CNIC state
   - payout destination set
   - COD eligible
2. Seller can upload exactly:
   - CNIC front
   - CNIC back
   - selfie holding the CNIC, card legible
3. Seller enters the CNIC number only for normalization/fingerprinting.
   - Never persist the full CNIC number.
   - Normalize the 13 digits.
   - Persist an HMAC fingerprint using a server-side secret and `cnic_last4`.
4. States:
   `not_submitted -> submitted -> under_review -> verified`
   or `under_review -> rejected(reason) -> resubmit`.
5. Rejection reasons must be the existing closed set:
   - `illegible`
   - `expired_card`
   - `name_mismatch`
   - `selfie_mismatch`
   - `card_not_held`
   - `suspected_forgery`
   - `duplicate_cnic`
6. Resubmission must be rate-limited and must not overwrite the prior audit
   decision.
7. Seller can set or replace one payout destination:
   - bank/IBFT
   - JazzCash
   - Easypaisa
8. Validate and normalize destinations in Go, not only in the browser.
   - Bank: bank name plus valid Pakistani IBAN/account identifier.
   - Wallet: normalized Pakistani mobile number.
   - Always require account-holder name.
9. Seller-facing reads should expose only the masked destination. A replacement
   write can accept the full identifier again.
10. A payout request must fail unless:
    - seller has available earnings
    - CNIC is verified
    - payout destination exists
11. A payout request snapshots the complete destination into the payout row so a
    later destination edit cannot redirect an already requested transfer.

### Operations flow

1. Separate CNIC review queue with oldest/SLA-risk items first.
2. Opening/claiming a submission moves it to `under_review` atomically.
3. Staff can view each private document only through authenticated operations API.
4. Every document view writes `cnic_document_access_log`.
5. Verify or reject with a structured reason.
6. On decision:
   - update current account verification axis
   - preserve immutable submission/audit result
   - create durable in-app notification
   - publish the existing SSE notification hint after commit
   - physically delete all three private objects
   - mark media/doc rows deleted
7. A duplicate fingerprint submitted by another account must be flagged as
   `duplicate_cnic`; journey-test this.
8. Manual payout queue must show the destination snapshot needed to make the
   off-platform transfer.
9. Mark-paid requires a manual bank/wallet/cash reference.
10. Mark-failed requires an operations note; a failed payout must not silently
    consume available earnings forever. Verify the current balance formula and
    expected retry behavior.

### Security invariants

- No CNIC document has a public URL.
- The public `/media/*` handler cannot resolve private verification objects.
- Seller cannot read another seller's document.
- Seller cannot call staff review/read endpoints.
- Every staff view is audited.
- Full CNIC number is never stored or logged.
- Full payout destination is returned only to the owner where strictly needed
  and to authorized operations; prefer masked seller reads.
- Decisions and payout requests are transactional.
- Notification publishing happens after commit.

## Suggested backend API surface

Names may be adjusted to match repository conventions, but keep handlers thin.

Seller:

- `POST /v1/me/verification-media`
  - multipart private image upload
  - returns opaque media ID, kind is assigned on submission rather than trusted
    from storage path
- `GET /v1/me/payout-readiness`
- `POST /v1/me/cnic-submissions`
- `PUT /v1/me/payout-destination`
- existing `POST /v1/me/seller/payouts` gains readiness enforcement

Operations:

- `GET /v1/maintenance/cnic-submissions?state=...`
- `GET /v1/maintenance/cnic-submissions/{submissionID}`
- `GET /v1/maintenance/cnic-submissions/{submissionID}/documents/{kind}`
- `POST /v1/maintenance/cnic-submissions/{submissionID}/actions`
  - `start_review`
  - `verify`
  - `reject`

The authenticated document route should stream bytes with the recorded content
type, `Cache-Control: no-store, private`, `X-Content-Type-Options: nosniff`, and
no URL that bypasses authorization.

## Suggested implementation order

1. Repair the partial media/config draft enough to compile.
   - Replace the nonexistent `pg.ErrNotFound` with a media-domain error.
   - Run `make api-generate`.
   - Ensure every `ObjectStore` implementation/test double implements `Open`.
2. Review and tighten migration 16 without applying it to `preloved` yet.
3. Add payout-readiness SQL queries in a focused query file (or
   `payments.sql` if keeping the capability together).
4. Add explicit domain types and errors. Avoid raw string/state branching in
   HTTP handlers.
5. Wire a separate verification store in:
   - `apps/api/cmd/api/main.go`
   - `apps/api/testdata/world.go`
   - lifecycle cleanup (`Close` both stores)
6. Implement seller upload/submission/destination/readiness services and HTTP.
7. Enforce readiness and snapshot destination in `RequestPayout`.
8. Implement operations review/read/decision flow and cleanup.
9. Update `apps/api/openapi.yaml`; regenerate both clients:
   - `make contracts`
   - `cd apps/operations && pnpm contract`
10. Add pure web planners for:
    - CNIC submission form
    - payout destination normalization
    - readiness CTA/state
11. Add seller UI, preferably integrated into `/listings/payouts` or a clearly
    linked `/listings/verification` page.
12. Add operations route/navigation/queue/detail UI.
13. Add behavior-focused planner tests in both frontends.
14. Add PostgreSQL journeys before applying migration 16 to the app DB.
15. Run all gates; only then migrate `preloved` and restart the API.

## Required payout-readiness journeys

At minimum, add journeys that prove:

1. Seller with available earnings but no CNIC/destination cannot request payout.
2. Destination alone is insufficient.
3. Submitted CNIC cannot unlock payout before staff verification.
4. Non-admin cannot access queue or document bytes.
5. Admin document read is audited.
6. Admin rejection stores the structured reason, notifies seller, deletes private
   objects, and allows rate-limited later resubmission.
7. Admin verification stores last four/fingerprint, not the full CNIC, notifies
   seller, and deletes private objects.
8. Same normalized CNIC on a second account is flagged `duplicate_cnic`.
9. Verified seller with a destination can request an amount no greater than
   available earnings.
10. Requested payout contains an immutable destination snapshot.
11. Editing destination after request does not alter the operations payout record.
12. Mark-paid requires manual reference and updates seller notification/history.
13. Mark-failed requires note and makes the amount available for a new request if
    that is the intended balance policy.
14. Repeated/stale review decisions and payment decisions fail idempotently.

Do not arrange API-visible state directly with SQL where the API can arrange it;
drive the real backend flow. Direct SQL is appropriate only for assertions that
the API deliberately does not expose, such as confirming the full CNIC was not
stored or an access log row exists.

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
GOCACHE=/tmp/preloved-go-cache go test ./internal/media ./internal/paymenttracking ./internal/httpapi
```

Real journeys need permission to connect to local PostgreSQL under a restricted
agent sandbox:

```sh
cd /Users/habib/preloved/monorepo/apps/api
GOCACHE=/tmp/preloved-go-cache go test -count=1 -v ./journey -run 'Payout|CNIC|Verification'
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

Before applying the migration to the app DB:

```sh
cd /Users/habib/preloved/monorepo/apps/api
goose -dir migrations postgres \
  'postgres://preloved:preloved@localhost:5433/preloved_test?sslmode=disable' status
```

After every gate is green, restart the API through `make api-run`, verify
`http://localhost:8080/healthz`, and manually inspect the seller and operations
pages. Do not restart over the currently healthy API with a build that has not
passed the gates.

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

## Definition of done for Claude's next handoff

Do not report payout readiness complete until:

- the current source compiles
- migration 16 is reviewed and journey-tested
- seller can submit CNIC and destination
- staff can securely review and decide CNIC
- documents are private, access-audited, and deleted after decision
- duplicate CNIC is flagged
- payout request is blocked until verified plus destination set
- destination is snapshotted into the payout request
- operations can see the snapshot and record manual outcome
- account/readiness projections update correctly
- OpenAPI and both generated TypeScript clients are current
- focused and full Go suites pass against PostgreSQL
- web and operations verification/builds pass
- the development DB is migrated only after the above
- the restarted API health endpoint succeeds

If any item is unverified, describe it as incomplete rather than silently
narrowing the task.
