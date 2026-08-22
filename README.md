# Preloved

A peer-to-peer fashion resale marketplace for Pakistan. Product strategy,
market research and roadmap live in [`docs/PRODUCT_PLAN.md`](docs/PRODUCT_PLAN.md).

## Layout

```
apps/                 top-level units, each with its own toolchain
  api/                Go — system of record: auth, listings, orders, ledger, payouts
                      listing conversations, model adapters, and openapi.yaml
  web/                Next.js — buyer and seller PWA, plus the SEO surface
  operations/         React + TypeScript — noindex internal staff portal
  e2e/                Playwright — drives web against a running api
infra/                deployment
  local/              docker-compose dependencies for development
  terraform/          cloud provisioning
docs/
  adr/                architecture decision records
  SIGNUP.md           account model and signup flows
  TESTING.md          journey-first test strategy and edge-case matrix
```

There is deliberately no `packages/` directory. A shared-package boundary earns
its keep at the second consumer — a Capacitor wrapper, an admin app — and until
then the generated API client belongs in the one app that uses it.

## Service boundaries

Three application processes, and the rules between them are load-bearing rather
than stylistic.

**`api` owns all state.** It owns the Postgres schema and every migration. It is
the only service that writes application data.

**Model providers never own application data.** `api` sends the current listing
context, accepts structured proposals, validates them, and persists the result.
Local development calls Ollama; production calls Alibaba Model Studio through
the same OpenAI-compatible adapter.

**Money never crosses a service boundary.** Escrow, payouts, withholding and the
order state machine live entirely in `api`, inside single Postgres transactions.
Nothing AI-adjacent touches them.

**Interactive model calls are bounded and optional.** A listing turn has a
ten-second deadline, is persisted before inference, and has no inline retry. If
the provider is down, the same API response preserves the draft and tells the
web app to show the manual form.

**Cross-service calls carry an idempotency key.** Retries are inevitable;
double-paying a seller is not acceptable.

## Getting started

Prerequisites: Go, Node with pnpm, Ollama, Docker.

```sh
make help          # list available targets
make up            # start Postgres and Redis
make dev           # start dependencies and print the app commands
make api-run       # terminal 1: migrate, then run API with local OTP echo
make web-dev       # terminal 2: web app showing the echoed OTP
make operations-dev # terminal 3: internal portal on localhost:3100
```

After entering a phone number, the development code is shown on the code-entry
screen. Production still refuses OTP echoing; override any local default by
exporting the corresponding environment variable before running the target.

## Conventions

- Listing prices are whole PKR integers. Ledger and settlement arithmetic uses
  integer minor units behind the money domain boundary.
- The API contract is defined in `apps/api/openapi.yaml` first; server stubs and
  the TypeScript client are generated from it, not hand-written in parallel.
- Consequential decisions get an ADR in `docs/adr`.
We need to implement the counter offer feature as well
- 
