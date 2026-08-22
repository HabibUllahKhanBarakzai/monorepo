# ADR 0003: Go owns conversational listing intake

- Status: accepted
- Date: 2026-08-15

## Context

Listing creation needs several seller turns, structured extraction from text and
images, canonical category values, and a recoverable fallback when inference is
slow or unavailable. The first implementation placed a linear six-step workflow
in a FastAPI and LangGraph service. It contained one model call, no conditional
branches, no tools, and no interruptible long-running execution. Application
state still belonged to the Go API, which made the checkpoint database a second
copy without making it authoritative.

Local development uses Ollama while production uses Alibaba Model Studio. Both
offer an OpenAI-compatible chat-completions boundary.

## Decision

The Go API owns listing-intake sessions, ordered turns, confirmed fields and
idempotency. It calls the configured model provider through a narrow
`ListingExtractor` interface. The request is persisted before inference; one
call is allowed a maximum of ten seconds and is never retried inline. A failure
returns the current state with `degraded=true`, allowing the web application to
continue with manual fields.

Ollama is the development provider. DashScope is required in production. Both
receive the same prompt and structured JSON contract, and every returned patch
is revalidated against Go-owned definitions before persistence.

## Consequences

- There is one application service and one application database.
- Authentication, category definitions, state versions and listing validation
  cannot drift across languages.
- Completed turn retries are idempotent and failed turns can be explicitly
  retried with the same sequence and message identity.
- Python-specific model experimentation is less convenient.
- A separate workflow service may return if inference becomes a genuinely
  long-running, branching, tool-using process; it will still propose changes to
  Go rather than own marketplace state.
