# Preloved

A peer-to-peer fashion resale marketplace for Pakistan. Product strategy,
market research and roadmap live in [`docs/PRODUCT_PLAN.md`](docs/PRODUCT_PLAN.md).

## Layout

```
apps/                 top-level units, each with its own toolchain
  api/                Go — system of record: auth, listings, orders, ledger, payouts
                      also owns openapi.yaml, the API contract
  web/                Next.js — buyer and seller PWA, plus the SEO surface
  ai/                 Python — FastAPI + LangGraph: listing intake, search intent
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

Three processes, and the rules between them are load-bearing rather than
stylistic. Each one exists because breaking it causes a specific, expensive
class of bug.

**`api` owns all state.** It owns the Postgres schema and every migration. It is
the only service that writes application data.

**`ai` never writes application data.** It takes inputs, returns structured
output, and holds no application state. `api` persists the result. This is what
keeps schema ownership in one place. The only database `ai` owns is its own
LangGraph checkpoint store, which lives in a separate database so its DDL can
never race `api`'s migrations.

**Money never crosses a service boundary.** Escrow, payouts, withholding and the
order state machine live entirely in `api`, inside single Postgres transactions.
Nothing AI-adjacent touches them.

**Every `ai` call is a queued job, never a request-path call.** A seller submits
photos, `api` enqueues, a worker calls `ai`, `api` saves the draft. The
consequence is deliberate: if `ai` is down, listing creation degrades to the
manual form instead of failing.

**Cross-service calls carry an idempotency key.** Retries are inevitable;
double-paying a seller is not acceptable.

## Getting started

Prerequisites: Go, Node with pnpm, Python, Docker.

```sh
make help          # list available targets
make up            # start Postgres and Redis
make dev           # run all three apps
```

None of the three apps is scaffolded yet — this commit establishes the structure
only. See each app's README for what goes where.

## Conventions

- Money is always an integer count of paisa. Never a float, anywhere.
- The API contract is defined in `apps/api/openapi.yaml` first; server stubs and
  the TypeScript client are generated from it, not hand-written in parallel.
- Consequential decisions get an ADR in `docs/adr`.
We need to implement the counter offer feature as well
- 
