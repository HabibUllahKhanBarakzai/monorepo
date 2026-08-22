# Testing strategy

Preloved is tested **journey-first**. Almost every risk in this product lives in
a seam — between Postgres, the EMI/PSP, the courier, WhatsApp and the model provider —
and none of those seams is provable by unit-testing a function. So the primary
suite drives whole flows end to end and enumerates their edge cases
exhaustively rather than representatively.

## The four layers

**1. Journey tests** (`apps/api/journey/`) — Go. Real Postgres, real queue, faked
third parties behind the adapter interfaces, and an injected clock so a test can
advance 48 hours instantly. This is the centre of gravity.

**2. API surface coverage** — driven from `apps/api/openapi.yaml`. Two mechanical
gates rather than hand-written tests per endpoint:
  - every path × method × documented status is exercised at least once, and CI
    fails when coverage drops;
  - `schemathesis` generates requests from the spec and fuzzes every endpoint for
    5xx responses and schema violations.

  Hand-written tests then spend their budget on journeys, not on the boring cases.

**3. Playwright** (`apps/e2e/`) — scoped to what only a browser can prove. Not
business rules.

**4. A thin unit floor** — only where the layers above structurally cannot reach:
money arithmetic, the Roman Urdu normaliser, the order state-machine transition
table, and withholding calculation. Four areas, deliberately.

## Invariants asserted at the end of every journey

- **The ledger sums to zero.** Enforced by a deferred constraint trigger, so any
  journey that commits has already proven it — the database runs this assertion
  in production too.
- `escrow_held` and every `user_wallet` balance is exactly the expected figure,
  not merely non-negative.
- **No legal name appears in any API response.** Counterparties see display
  handles only (§4.3).
- **No shipping address is visible to a counterparty** — only to the courier layer.
- No orphaned `ledger_transactions` without entries.

---

# Journey matrix

Cases marked **race** are concurrency tests and need parallel requests, not
sequential steps.

## Auth and onboarding

- OTP: correct, wrong code, expired code, replayed code, rate-limited requests
- Phone normalisation: `03001234567`, `+923001234567`, `0092300…`, spaces, dashes
- **One account per number** (§4.3) — second signup on the same number rejected
- **race** two concurrent signups on the same number → exactly one account
- Handle: taken, reserved, invalid characters, case collisions
- CNIC verified before first payout above threshold; payout without CNIC blocked
- Same CNIC on a second account → flagged
- Role transitions: buyer → seller; buyer cannot reach admin routes
- Session: expired token, revoked token, token from a deleted account

## Listing creation

- Condition disclosure (§4.4) — **all** problems returned at once, not the first:
  fewer than 5 photos, missing tag shot, missing flaw shot, empty flaw text,
  missing condition rung
- Stitched: measurements required (kameez length, bust, shoulder)
- Unstitched: metres and piece count required, size must be **absent**
- Brand + collection + year; unknown brand; free-text brand
- Occasion and fabric tags outside the allowed set → rejected
- Replica labelled → allowed; replica unlabelled → report path → ban
- Price far above comparable sold items → guidance surfaced, listing still allowed
- Lifecycle: draft → moderation → published → reserved → sold → archived
- **Every illegal transition rejected** (e.g. sold → published, reserved → draft)
- Edit while published (allowed), while reserved (blocked), after sold (blocked)
- **Model provider unavailable → falls back to the manual form**, listing still creatable
- AI returns low-confidence fields → surfaced for correction, never silently accepted
- AI returns a malformed draft → rejected, manual form offered
- Image upload: oversized file, wrong MIME type, corrupt image, upload abandoned midway

## Search and browse

- Roman Urdu variant matrix: `shadi`/`shaadi`/`shadee`, `jora`/`joda`/`jorra`/`jodaa`,
  `maxi`, `frock`, `khussa`, `lawn suit` — each must find the corresponding listing
- Urdu script query against a Roman Urdu listing
- **A listing that just sold disappears from results immediately** — no index lag
- Reserved listing visibility follows policy
- Filters: occasion, fabric, brand, collection, stitched/unstitched, price range, city, size
- Filter combinations that legitimately return zero results
- Zero-result queries recorded, for dictionary curation
- Pagination stability while listings are being published concurrently
- Natural-language query → structured filters (AI path); AI down → keyword fallback

## Offers and messaging

- Offer below the seller's floor; on own listing; on a reserved item; on a sold item
- Counter-offer, offer expiry, offer accepted after expiry
- **race** two offers accepted concurrently on one item → exactly one wins
- **Off-platform leakage masked** (§9): digits, spaced digits, `zero three double zero`,
  WhatsApp/Telegram mentions, email addresses, numbers written in Urdu script

## Checkout — the money core

- **race — two buyers check out the same one-of-one listing concurrently → exactly
  one succeeds, the other gets a clean "no longer available".** The single most
  important test in the suite.
- Fee appears as a visible line item, never folded into the price (§3.3)
- Prepaid: escrow held, ledger balanced, correct account movements
- COD gating (§4.1), each rejected with its own reason:
  - new account with no completed prepaid order → COD unavailable
  - amount above the seller's per-item COD ceiling
  - amount above the trust-score ceiling
  - seller opted out of COD for this item
  - advance shipping fee not paid → order not created
- Withholding: 1% on digital, 2% on COD, recorded to `withholding_payable`
- Buyer address in an unserviceable city → blocked at checkout with the reason
- Courier rate lookup fails → checkout degrades predictably
- Payment gateway: timeout, decline, insufficient funds, partial capture
- **Webhooks:** duplicate delivery (idempotency key collides), out-of-order arrival,
  unknown order reference, invalid signature, webhook for an already-refunded order
- Rounding: fee and withholding on awkward amounts reconcile to the paisa
- Checkout abandoned after payment intent created but before capture

## Fulfilment

- Label generated; **no seller-side printing required** — QR at drop-off
- Self-ship: tracking number validated against the carrier API **before** escrow
  release; invalid number; number belonging to a different carrier; number never scanned
- **Order confirmation gate** — an unconfirmed COD order is never dispatched
- Courier webhook burst (many events in seconds) absorbed without loss
- Duplicate `delivered` event → 48h window not restarted
- `delivered` arriving before `dispatched` (out of order)
- RTO: delivery refused → seller reimbursed from the RTO pool
- RTO when the pool has insufficient balance
- Parcel lost in transit; parcel delivered damaged

## Dispute and return

- Boundary: opened at 47h59m (accepted), at 48h01m (rejected)
- Opened without photo evidence → rejected
- Each structured reason code
- **Funds remain held for the entire dispute** — payout cannot fire mid-dispute
- Resolved for buyer → refund; for seller → release; split resolution
- 72h SLA breach recorded
- Dispute attempted after payout already released → must be impossible; assert it
- Buyer opens a dispute, then withdraws it

## Payout and reconciliation

- Escrow releases **exactly** at `delivered + 48h` — not at 47h, not at 49h
- Payout blocked without CNIC verification
- Payout to bank/IBFT, JazzCash, Easypaisa
- Batch where one payout fails → ledger stays consistent, others still settle
- Duplicate payout attempt → idempotency key rejects the second
- Payout attempted during an open dispute → blocked
- Withholding deducted and posted before the seller's net lands in the wallet
- Reconciliation against a PSP statement that disagrees with the ledger

## Tax and compliance

- Monthly STR statement for a month containing prepaid, COD, refunds and RTOs
- Withholding totals in the statement reconcile exactly to `withholding_payable`
- A month with zero transactions still produces a valid statement

---

# Playwright scope

Only what a browser proves. Every spec runs on an emulated mid-range Android
profile with 3G throttling — that is the device and network the market actually has
(§6.1).

- Seller listing flow with a real 12MP photo upload over throttled 3G
- **Client-side compression happens before upload** — assert transferred bytes
- **Upload survives a dropped connection and resumes** (kill the network mid-request)
- Offline → back online mid-flow
- Buyer protection fee visible as a line item at checkout
- Roman Urdu query typed into the real search box
- Back button mid-checkout; double-clicking the pay button → one order, not two
- Urdu locale and RTL, once it exists
- **Web vitals captured against the p75 LCP < 2.5s budget**, failing the build when exceeded

---

# Mechanics

**Fakes.** The PSP, courier and WhatsApp partners are faked behind their
adapter interfaces, and each fake can be told to time out, duplicate a webhook,
reorder events, or fail. Nightly runs additionally exercise real PSP and courier
sandboxes. Listing-intake journeys replace only the remote OpenAI-compatible
HTTP endpoint, so the real Go model adapter, router, authentication and Postgres
persistence remain in the test.

**Clock.** Injected via `internal/clock`. Journeys advance time rather than
waiting, which is the only way the 48-hour rules are testable at all.

**Database.** Clone a Postgres **template database** per test rather than
re-running migrations; run journeys in parallel with one database each.

**Fixtures.** Builders in `apps/api/testdata` — `NewSeller().WithCNIC().Build()` —
plus a deterministic seeded corpus for the search relevance matrix.

**CI.** Every PR: unit floor, journeys, schemathesis, spec-coverage gate, and a
4–5 spec Playwright smoke. Nightly: full Playwright matrix, real partner
sandboxes, and a migration up/down/up check.
