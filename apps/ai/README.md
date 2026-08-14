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
  main.py           FastAPI app
  intake/           photos + text -> structured listing draft
  graphs/           LangGraph graphs (uncertainty review loop)
  search/           natural-language query -> structured filters
```

## Cost is a design constraint

Listings outnumber sales roughly four to one at the target sell-through, so
per-listing inference cost multiplies by four before it meets any revenue.
Against a thin take rate that matters. Three levers, in order of effect:

1. Client-side downsampling before upload — full-resolution images cost roughly
   3x the vision tokens.
2. Prompt caching — the category schema, condition ladder and Roman Urdu
   glossary are a large identical prefix on every call.
3. The Batch API for draft generation — it is already a background job, so the
   50% discount costs nothing in user-visible latency.

Measure before choosing a smaller model; the three levers above land most of the
saving without touching model choice.

## Note on Python version

`pyproject.toml` requires >=3.14. Verify the whole chain installs — FastAPI,
langchain, langgraph, the Postgres checkpointer — before committing to it.
Native-extension dependencies sometimes lag a new CPython by months.
