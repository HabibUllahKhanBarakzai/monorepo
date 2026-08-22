# Preloved Operations

Internal React + TypeScript SPA for order operations and listing moderation. It is deliberately separate from the customer-facing Next.js application and is marked `noindex`.

## Local development

Run the API first, then the portal:

```bash
make api-run
make operations-dev
```

Open `http://localhost:3100`. Vite proxies `/v1` and `/media` to `http://localhost:8080`, which keeps the HttpOnly session cookie on the portal origin and avoids putting credentials in JavaScript.

## Production routing

Serve the built SPA and reverse-proxy these same-origin paths to the Go API:

- `/v1/*`
- `/media/*`

Do not deploy the static files on an unrelated origin and enable broad CORS. Staff sessions are designed for a same-origin portal. The Go API remains authoritative for every permission check and state transition.

## Structure

- `auth/` owns staff authentication and the portal access gate.
- `orders/` owns operational order read models and action planners.
- `moderation/` owns the listing review queue and decisions.
- `api/` is the single network boundary and generated OpenAPI contract.
- `core/` contains genuinely shared formatting and remote-data primitives.

Run `pnpm verify` before shipping. Regenerate contract types with `pnpm contract` after changing `apps/api/openapi.yaml`.
