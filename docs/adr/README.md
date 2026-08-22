# Architecture decision records

Short documents recording a consequential decision, the constraints in force
when it was made, and what was given up. One file per decision, numbered,
append-only — a superseded ADR is marked superseded rather than edited, because
the point is to be able to reconstruct *why* six months later.

Start from [`0001-record-architecture-decisions.md`](0001-record-architecture-decisions.md),
which is also the template.

## Decisions taken but not yet recorded

Reasoning for these exists only in chat history and should be written up before
it evaporates:

- **Go for the backend**, over Django and FastAPI. Turns on the ledger's type
  safety and keeps one application-state owner.
- **Next.js PWA, web-first**, over the product plan's Android-first
  React Native / Flutter position. WhatsApp being the transactional channel is
  what makes the trade affordable, since push notifications were never load-bearing.
- **Go-owned conversational listing intake**, calling model providers directly.
  Recorded in ADR 0003.
- **Human-operated back office at MVP** — manual payout batches, disputes
  resolved by a person — with admin tooling read-direct / write-via-API.
- **Prepaid-only at launch, COD deferred**, if that cut is confirmed.

## Open, and blocking

- **Buyer protection fee: 5% + PKR 50, or 10%?** The product plan §3.3 says the
  former, Linear PRE-21's acceptance criteria say the latter. They contradict,
  10% is above Vinted's own rate, and checkout cannot be built until it is
  settled. Configuration in `apps/api` defaults to 5% + PKR 50 so the ambiguity
  does not silently become a decision.
