# 1. Record architecture decisions

- **Status:** accepted
- **Date:** 2026-08-08

## Context

Preloved is being built by one person, against a market where several
constraints are non-obvious and externally imposed: COD is 85–90% of orders and
return-to-origin runs 30–45%, buyer funds cannot legally be held without a
licensed partner, and the FBR treats marketplaces as collection agents. Decisions
made under those constraints will look arbitrary in six months, and the reasoning
will not survive in chat logs or commit messages.

There is also a practical failure already visible in this project: the product
plan and the Linear backlog disagree on the buyer protection fee, and neither
records which number was decided or when. That is the exact class of problem
these records exist to prevent.

## Decision

Record consequential architecture decisions here as numbered Markdown files.

Consequential means: expensive to reverse, or a constraint future work must
respect. Framework and language choices, service boundaries, data ownership,
money handling, compliance mechanics, and anything traded off against the launch
calendar. Not routine library picks.

Records are append-only. A decision that changes gets a new ADR that supersedes
the old one; the old file stays, marked superseded, with a pointer forward.

## Consequences

Some overhead per decision, and a habit to maintain. In exchange, the reasoning
behind a constraint is recoverable without archaeology, and disagreements like
the fee ambiguity get a single place to be resolved rather than living in two
documents that quietly contradict.

## Template

```markdown
# N. Title in the imperative

- **Status:** proposed | accepted | superseded by ADR-M
- **Date:** YYYY-MM-DD

## Context
The forces in play. What made this a decision rather than an obvious call.

## Decision
What was chosen, stated plainly.

## Consequences
What this makes easier, what it makes harder, and what was given up.
```
