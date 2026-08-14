# apps/api — Go

The system of record. Owns the Postgres schema, every migration, the API
contract, and all money movement.

Module path: `github.com/prelovedpk/preloved/apps/api`

## Layout

Packages are created when the work that needs them starts, not in advance. What
exists today is the ledger slice:

```
cmd/api/          entrypoint
internal/
  money/          Paisa, BasisPoints, rate arithmetic
  pg/             pool construction, transaction helpers
  store/          sqlc-generated queries and row types  [generated]
  listing/        catalogue coordination, seller offers, inventory, lifecycle
  media/          local, S3, and GCS object-store adapters
migrations/       goose SQL migrations
journey/          system-of-system tests (see docs/TESTING.md)
testdata/         fixture builders
```

Arriving with the feature that needs it, in roughly this order — `config` and
`httpapi` with the first endpoint; `account` with phone OTP signup; `clock` with
escrow timing; `listing`, `search`; `order`, `payment`, `carrier`, `notify`,
`worker` and `cmd/worker` with checkout and fulfilment; `payout` and `tax` with
release and reconciliation. `openapi.yaml` lands with the first endpoint too.

The conventions below apply whenever those packages appear, so the decisions are
made once rather than per-feature.

Packages are organised **by domain, not by layer**. There is no `models/`,
`services/`, or `utils/` package: layer-oriented packages in Go collapse into a
shared `models` package that everything imports, and then into import cycles.
`order` owns its own types and rules.

There is no `pkg/` directory. `pkg/` exists to publish libraries for external
consumers; this is an application, so everything private lives under `internal/`
where the compiler enforces it.

Handlers in `httpapi` stay thin — decode the request, call one domain function,
encode the result. Business rules never live in a handler, because a handler is
the one place they cannot be unit-tested without HTTP.

## The contract

`openapi.yaml` is the source of truth for the HTTP surface. Server interfaces
here and the TypeScript client in `apps/web` are both generated from it by
`make contracts` — never hand-written in parallel, because three languages
describing one payments API is how they drift.

It lives here rather than in a shared package because this service is the only
thing that implements it. Move it out when a second implementation exists.

## Choices

- **`sqlc` + `pgx`, not an ORM.** Queries are written as SQL and compiled to
  typed Go. Ledger and reconciliation queries are the ones that must be exactly
  right, and they are clearer as SQL than as a query builder.
- **`goose`** for migrations, plain SQL up and down.
- **Money is `money.Paisa`, a named `int64`.** Mixing an amount with a plain
  integer is a compile error. There is no float in this codebase.
- **Compliance is in the domain model, not bolted on.** Withholding and the
  monthly FBR statement belong in migrations from the start, per the product
  plan §10.
- **Integrations sit behind interfaces** — `PaymentProvider`, `Carrier`,
  `NotificationChannel`. Every one of these partners gets swapped or
  supplemented; adapters, not inline calls.

## Rules

Balances are never stored. A balance is the sum of an account's entries, and the
sum-to-zero invariant is enforced by a deferred constraint trigger in Postgres
rather than in Go — so admin tooling and a stray `psql` session cannot write an
unbalanced transaction either.

Corrections are reversing entries. The ledger is append-only.

Never block a request on a third party. Payment gateways and courier APIs take
seconds; accept, enqueue, return.

## Conventions

**Queue: `river`, not `asynq`.** `river` is Postgres-backed, so enqueuing a job
participates in the same transaction as the write that caused it. A Redis-backed
queue cannot, and the failure that allows is concrete: an order rolls back after
"release escrow" was already enqueued, and a seller is paid for an order that
does not exist.

**Time comes from `clock.Clock`, never `time.Now()`.** Escrow releases at
`delivered + 48h`, the dispute window is 48h, the COD confirmation gate times
out. An injected clock is the only thing that makes those rules testable without
waiting two days.

**Reads and writes are routed explicitly.** `pg` exposes a reader and a writer;
writer access is opt-in and therefore visible in review. Admin tooling reads a
replica, so this matters before the replica exists.

**State transitions are named exported functions** on the owning package —
`order.Reserve`, `order.MarkDelivered`, `payout.Release`, `listing.Publish`.
Every entry point (HTTP handler, worker job, admin endpoint) calls the same one.
A transition implemented twice will diverge.

**Problems are typed, and collected.** A seller missing three of the required
condition disclosures sees all three, not the first. Return `[]Problem` where an
operation can be partly valid; sentinel errors and `errors.As` where it cannot.

**Rule-heavy operations take a read model.** `order.FetchCheckoutContext` returns
one typed struct holding listing, seller, address, courier quote, COD eligibility
and trust tier. Handlers never assemble that themselves.

**Interfaces are declared where they are consumed.** `order` declares the narrow
`CarrierQuoter` it needs; `carrier` does not export a wide interface for everyone.
This is the Go inversion of the usual dependency-inversion advice.

**Query vocabulary lives in named sqlc queries**, in business language —
`ListPublishedListingsVisibleTo`, not a generic select with a hand-written
`WHERE` in Go. The availability filter exists in exactly one query.

**Domain events are registered in one map** that fails loudly on an unregistered
event, so a half-wired notification is a startup error rather than a silently
dropped WhatsApp message.

## Testing

Journey-first — see [`docs/TESTING.md`](../../docs/TESTING.md). Journeys live in
`journey/`, fixtures in `testdata/`, and the thin unit floor sits in-package
beside the code it covers.

## Listing media storage

`MEDIA_STORAGE=local` is the development default. Files are written below
`var/media` and served from `/media`; the committed `.gitkeep` creates the local
directory while uploaded files remain ignored.

- Local: `MEDIA_LOCAL_ROOT` and `MEDIA_PUBLIC_BASE_URL`.
- S3: `MEDIA_STORAGE=s3`, `MEDIA_BUCKET`, `MEDIA_REGION`, optional
  `MEDIA_PREFIX`, `MEDIA_ENDPOINT`, `MEDIA_PATH_STYLE`, and a public/CDN base
  URL. Credentials use the AWS SDK default chain.
- Google Cloud Storage: `MEDIA_STORAGE=gcs`, `MEDIA_BUCKET`, optional
  `MEDIA_PREFIX` and public/CDN base URL. Credentials use Application Default
  Credentials.

The database stores provider plus object key, never a permanent delivery URL.

## Product and listing model

Product types define attribute schemas; categories remain the browsing tree.
Products hold shared descriptive data, variants hold purchasable configurations,
listings hold seller-specific offer data, and `listing_variant_offers` owns each
variant's price and stock.
The common one-of-one form creates a default variant automatically in the same
transaction. See
[`ADR 0002`](../../docs/adr/0002-separate-products-variants-offers-and-inventory.md).
