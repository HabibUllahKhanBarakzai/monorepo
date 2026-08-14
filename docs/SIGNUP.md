# Accounts and signup

How buyers, solo sellers and boutique sellers get onto the platform, what each
step collects, and what each verification state unlocks.

> The nine decisions from the account-model discussion are written here as
> **assumptions**, marked *(assumed)*. They are reversible now and expensive
> later — confirm or override before the schema lands.

## The structural rule

**Selling is a capability, not a user type.** Every account can buy from the
moment it exists; selling is enabled by a `sellers` row existing. There is no
"buyer role."

This follows from the market: §8 tracks seller relist rate and buyer repeat
purchase rate as overlapping populations, and §4.3 caps accounts at one per phone
number — so a woman who buys a preloved outfit and sells last season's cannot be
made to hold two accounts.

| Account shape | Expressed as |
|---|---|
| Buyer | every `users` row — no marker needed |
| Solo seller | `sellers` row, `kind = 'solo'` |
| Boutique seller | `sellers` row, `kind = 'boutique'` |
| Admin | `staff_role` on `users`, never via public signup |

Solo and boutique share one table. Escrow, payouts, COD gating and disputes are
identical; the differences are presentation and a few limits, which is a
discriminator rather than a second table.

---

# Stage 1 — Account creation (all three paths)

## 1.1 Phone number

Input is normalised to E.164 before anything else. Accept and normalise
`03001234567`, `+923001234567`, `00923001234567`, and any of those with spaces or
dashes, to `+923XXXXXXXXX`.

If the number already has an account, route to login rather than erroring —
one account per number is a hard rule (§4.3), and the person controls the number,
so telling them it exists leaks nothing.

Rate limited per number and per IP.

## 1.2 OTP

- Six digits, five-minute expiry, three attempts before a fresh code is required
- Resend on a cooldown
- Delivered through the `NotificationChannel` adapter, so the provider is
  swappable — every partner in this stack gets replaced (§10)
- SMS primary. WhatsApp is the transactional channel for everything *after*
  signup (§6.1), but a first-time user has no established WhatsApp thread

**On success, one transaction creates both the `users` row and its `user_wallet`
ledger account.** Separating these produces users without wallets and payouts
that fail at the worst possible moment.

## 1.3 Handle and locale

- `display_handle` — lowercase, 3–30 chars, `[a-z0-9_.]`, unique, checked against
  a reserved list (`admin`, `preloved`, `support`, `official`, …). Suggest
  alternatives when taken.
- `locale` — `en` or `ur` *(assumed: collected here, per §6.1's Urdu UI option)*

**Not collected at signup:** legal name, email, address, CNIC, payout
destination, gender, date of birth. Each has a later step where it is actually
needed. Every extra field here costs conversion, and this market's users are on
patchy connections.

### State after Stage 1

Can browse, follow, save, and buy. **Cannot** list, and cannot be paid out.

---

# Stage 2a — Buyer

There is no Stage 2 for a buyer. Signup is complete.

Collected later, when needed:

| Later step | Trigger |
|---|---|
| Delivery address | first checkout |
| Review attribution preference | profile settings |

**Identity is handle-only for everyone, always.** Real names are never shown to a
counterparty and shipping addresses are visible only to the courier layer (§4.3) —
that is the floor, not a setting. *(assumed interpretation:* the "anonymity
option" in §4.3 is the additional choice to have reviews you leave attributed as
"Verified buyer" instead of your handle. Confirm this reading.*)*

---

# Stage 2b — Solo seller

Entered from an existing account via "Start selling". Signup is never forked at
Stage 1 *(assumed)* — forking duplicates OTP handling and blocks the common case
where a buyer decides to sell months later.

1. **City** — required. Drives courier serviceability and rate quoting.
   Acquisition targets Lahore and Karachi (§5), but signup is **not** restricted
   to them; national shipping exists from launch. Set expectations rather than
   blocking.
2. **Seller terms** — explicit acceptance of three things, not a single checkbox:
   - the replica policy (labelled replicas allowed, misrepresentation is a
     permanent ban — §9)
   - condition disclosure obligations (5 photos, tag shot, flaw shot, flaw text —
     §4.4)
   - that negotiation and payment stay on-platform (§9)
3. Creates the `sellers` row with `kind = 'solo'`, `cod_enabled = false`,
   `cod_ceiling_paisa = 0`, `trust_tier = new`.

**Payout details are deliberately not collected here.** CNIC and a payout
destination are requested after the first sale, because §4.3 only requires CNIC
before the *first payout* — and asking a woman for her CNIC before she has sold
anything is a large, avoidable drop-off.

### State after Stage 2b

Can create and publish listings. COD is off. Cannot be paid out.

---

# Stage 2c — Boutique seller

Everything in Stage 2b, plus:

1. **Storefront name** — required, unique, public
2. **Storefront slug** — derived from the name, editable, immutable once traffic
   exists. This is an SEO surface (§10), so it should not churn.
3. **Optional branding** — logo, banner, bio
4. **FBR registration status** — *(open question, not assumed)* whether the seller
   holds an NTN. Withholding treatment in Pakistan differs by filer status, and
   the Finance Act 2026 makes marketplace operators responsible for collecting
   sales tax on facilitated supplies (§2.3). Capture the field; confirm the rate
   consequences with a tax advisor before wiring them into `tax`.
5. Creates the `sellers` row with `kind = 'boutique'`.

**The storefront auto-publishes; listings are moderated** *(assumed)*. §5's
fastest path to a stocked catalogue is converting existing Instagram sellers, and
gating storefront creation behind manual review directly slows the thing the cold
start depends on. Quality control belongs on listings (PRE-31), where the
counterfeit risk actually lives.

---

# Verification — four independent axes

Not one `is_verified` flag. Collapsing these loses the gating the whole trust
architecture rests on.

| Axis | Established at | Unlocks |
|---|---|---|
| **Phone** | Stage 1 OTP | the account existing at all |
| **CNIC** | after first sale, before first payout | payouts above threshold (§4.3) |
| **Payout destination** | before first payout | bank/IBFT, JazzCash, Easypaisa |
| **COD eligibility** | after one delivered prepaid order | COD checkout; trust tier then governs the ceiling (§4.1) |

A seller can be phone-verified, listing actively, holding a completed sale, and
still unable to withdraw. That is correct and intended.

CNIC is culturally normal — every wallet in Pakistan asks for it.

---

# CNIC verification — manual at MVP

**Decision:** the seller uploads photographs; a human reviews them. No vendor, no
NADRA integration at launch.

This is the same concierge posture already chosen for payout batches and dispute
resolution, and at roughly 300 sellers in Phase 1 it is a few reviews a day.

## What the seller submits

1. CNIC **front**
2. CNIC **back** — carries address and expiry
3. **Selfie holding the CNIC**, card legible in frame

The held-card selfie is deliberate: a bare selfie can be a photograph of a
photograph, and holding the card is the standard low-tech liveness proof. It
costs nothing and materially raises the bar.

Client-side compression uses a **different, gentler profile than listing photos**
— compress a CNIC the way you compress a product shot and the reviewer cannot
read it. These uploads also happen on 3G on low-end Android (§6.1), so the upload
must resume like any other.

## Review states

```
not_submitted → submitted → under_review → verified
                                         ↘ rejected(reason) → resubmit
```

Rejection reasons are structured, not free text: `illegible`, `expired_card`,
`name_mismatch`, `selfie_mismatch`, `card_not_held`, `suspected_forgery`,
`duplicate_cnic`. The seller sees the reason and can resubmit; resubmission is
rate-limited.

**This is a queue with an SLA.** CNIC gates the first payout (§4.3), so a seller
who sold on Friday and waits until Monday is both a support ticket and a trust
event. Set a review SLA, notify on decision through WhatsApp, and surface pending
status in the seller dashboard.

## Storing the images — the part that needs care

CNIC images are the highest-value PII in this system, and IDV vendors covering
Pakistan report active deepfake and synthetic-CNIC attacks against local wallets.
Treat this store as hostile-adjacent:

- **A separate bucket from listing media**, with its own credentials. A
  misconfigured CDN rule on product photos must not be able to expose identity
  documents.
- **No CDN, no public URLs, ever.** Admin access only, via short-TTL signed URLs.
- Encrypted at rest under a key distinct from application media.
- **Delete the images once a decision is recorded.** This is the single most
  important rule here — it holds the liability window at days rather than years.
  Keep the decision, the reviewer, the timestamp, the reason, and `cnic_last4`.
- Every view is written to an access audit log: which admin, which seller, when.
- The full CNIC number is held only for the duration of review, then reduced to
  `cnic_last4`.

## What this does not achieve

§4.3 claims CNIC verification means "a scammer must burn a real identity." Manual
review does not deliver that. A reviewer cannot distinguish a good forgery from a
real card, and cannot establish that the card belongs to the person holding it —
only NADRA can, and Verisys is licensed exclusively to SBP-regulated entities.

So at MVP this deters *casual* fraud — someone unwilling to submit any document —
but not determined fraud. The compensating control is to **keep payout ceilings
and COD limits low until NADRA-backed verification exists**, rather than assuming
the deterrent the plan describes.

## Migration trigger

Move to NADRA-backed verification via the EMI partner when any of: review volume
exceeds what one person can clear inside the SLA; a confirmed forgery gets
through; or payout ceilings need to rise. The questions to ask partners are in
the EMI conversation list — this is not a build, it is an inherited capability.

---

# Rules and deferred decisions

**Admins are seeded or promoted via CLI** *(assumed)* — never a public endpoint,
never a self-service flag. One `admin` role for now; note that whoever resolves a
dispute should not be whoever releases the payout once there is a second person.

**Trust tier is stored, not derived** *(assumed)* — checkout needs it
synchronously to compute a COD ceiling, so a worker recomputes a denormalised
`trust_tier` on `sellers`.

**Deletion is soft only.** A user with ledger entries cannot be hard-deleted; the
ledger is append-only by design.

**A deleted account's phone number stays locked to it** *(assumed)*. Pakistani
SIMs are recycled, and inheriting a stranger's purchase history is worse than an
occasional support ticket.

**Guest browsing is allowed** *(assumed)* — required for the SEO surface (§10).
Auth gates at offer and checkout, not at browse.

**One user per seller account at MVP** *(assumed, and the most expensive to
reverse)*. `sellers` is keyed on `user_id`. Converted Instagram shops will share a
login, which is what happens in practice. Supporting boutique staff later means a
join table and a backfill — real work, not free.

**Deferred, recorded so they are not forgotten:** authenticator role for the
Verified tier (§4.4, Phase 2), Pro subscription tier (§3.3, Phase 3), boutique
staff accounts, admin impersonation for support (useful, dangerous, needs an
audit trail).

---

# API representation

`PublicUser` and `SelfUser` are **separate schemas** in `openapi.yaml`, not one
schema with optional fields.

| `PublicUser` | `SelfUser` |
|---|---|
| handle, join date, items sold, response time, ship-on-time rate, review histogram | everything, including `legal_name` and verification state |

Modelled as one schema with an optional `legal_name`, that field eventually gets
populated on a public endpoint. Two types makes the leak a compile error instead
of an incident.

Signup edge cases are enumerated in [`TESTING.md`](TESTING.md) under *Auth and
onboarding* — including phone-format variants, OTP replay, concurrent signup on
one number, and CNIC reuse across accounts.
