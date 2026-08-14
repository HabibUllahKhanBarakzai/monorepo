# apps/ai — FastAPI + LangGraph

Listing intake from photos and text, uncertainty review, and search intent
parsing. Exists as a separate service because LangGraph is Python-only and the
rest of the backend is Go.

## Boundaries

This service is stateless with respect to application data. It receives inputs,
returns structured output, and never writes to the app database — `apps/api`
persists everything. The only state it owns is the LangGraph checkpoint store,
which lives in its own database (`preloved_langgraph`) so its DDL can never race
`apps/api` migrations.

It is never on a request path. `apps/api` enqueues, a worker calls this service,
`apps/api` saves the result. If this service is down, listing creation degrades
to the manual form rather than failing.

## Layout

```
src/
  preloved_ai/
    app.py           application assembly and FastAPI boundary
    settings.py      Dynaconf loading and typed configuration validation
    settings.toml    safe defaults committed with the service
    operations/      operational endpoints such as health checks
    intake/          LangGraph runtime; listing workflow nodes come next
    search/          natural-language query -> structured filters (later)
```

Packages are grouped by product capability. Listing workflow state and nodes will
be added inside `intake/`; graph-specific objects will not leak into the HTTP
contract.

## Local development

The service requires Python 3.14 and uses `uv` for its environment and lockfile.

```sh
uv sync
uv run python -m preloved_ai.intake.checkpointing
uv run uvicorn preloved_ai.app:app --reload --port 8001
uv run pytest
```

From the repository root, the corresponding commands are `make ai-dev`,
`make ai-test`, and `make ai-verify`. After `make up`, run
`make ai-checkpoint-setup` once per deployment before starting the service.

Operational endpoints:

- `GET /health/live` confirms the process can serve requests.
- `GET /health/ready` confirms startup validated the checkpoint store and the
  service is ready for queued work. Model-provider checks will be added later.

Dynaconf loads committed defaults from `settings.toml`, optionally loads a local
`.env`, and then applies environment-variable overrides. Configuration uses the
`PRELOVED_AI_` prefix. For example,
`PRELOVED_AI_ENVIRONMENT=staging`, `PRELOVED_AI_DOCS_ENABLED=false`, and
`PRELOVED_AI_CHECKPOINT_DATABASE_URL=postgresql://...`.

Copy `.env.example` to `.env` for local overrides. Never commit `.env`; production
secrets should be injected by the deployment environment rather than written to
`settings.toml`.

The checkpoint setup command owns LangGraph's schema migration step. Application
startup only opens and validates that store, avoiding schema races when several
service replicas start together. Product messages and listing fields remain in
the Go API database; this database contains resumable graph state only.

## Cost is a design constraint

Listings outnumber sales roughly four to one at the target sell-through, so
per-listing inference cost multiplies by four before it meets any revenue.
Against a thin take rate that matters. Three levers, in order of effect:

1. Client-side downsampling before upload — full-resolution images cost roughly
   3x the vision tokens.
2. Prompt caching — the category schema, condition ladder and Roman Urdu
   glossary are a large identical prefix on every call.
3. Offline batching for evaluations and backfills. Interactive listing turns
   use the normal model API because the seller is waiting for the next question.

Measure before choosing a smaller model; the three levers above land most of the
saving without touching model choice.

## Note on Python version

`pyproject.toml` requires >=3.14. Verify the whole chain installs — FastAPI,
langchain, langgraph, the Postgres checkpointer — before committing to it.
Native-extension dependencies sometimes lag a new CPython by months.
