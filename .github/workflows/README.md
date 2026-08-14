# CI

Not yet written. When it is, the shape that matters for a polyglot monorepo:

**Filter by path.** A change to `apps/web` should not run the Go test suite or
build a Python image. One workflow per app, each gated on `paths:` for its own
directory plus anything it depends on — `apps/web` also depends on
`apps/api/openapi.yaml`, since its API client is generated from it.

**Check that generated code is current.** Run `make contracts` in CI and fail if
the working tree is dirty afterwards. Generated clients drifting from the spec is
the failure mode a contract-first setup is supposed to prevent, and it only holds
if something enforces it.

**Verify migrations apply and roll back.** Spin up Postgres as a service, run
`goose up` then `goose down` then `up` again. A migration whose `Down` was never
tested is not reversible, which matters most on the ledger tables.

**Pin toolchain versions** to match local development, so CI failures are
reproducible on a laptop.
