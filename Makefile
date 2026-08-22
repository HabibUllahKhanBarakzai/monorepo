COMPOSE := docker compose -f infra/local/docker-compose.yml

.DEFAULT_GOAL := help
.PHONY: help up down logs psql dev test lint fmt tools staff-create staff-promote \
        api-run api-test api-lint api-tidy api-generate \
        web-dev web-build web-lint web-verify \
        operations-dev operations-build operations-verify operations-contract \
        e2e e2e-install \
        migrate-up migrate-down migrate-status migrate-new \
        contracts

help: ## List available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ---- local dependencies ------------------------------------------------------

up: ## Start Postgres and Redis
	$(COMPOSE) up -d

down: ## Stop Postgres and Redis
	$(COMPOSE) down

logs: ## Tail dependency logs
	$(COMPOSE) logs -f

psql: ## Open a psql shell against the app database
	$(COMPOSE) exec postgres psql -U preloved -d preloved

# ---- all apps ----------------------------------------------------------------

dev: up ## Run every app against local dependencies
	@echo "Run each app in its own terminal: make api-run | make web-dev"

test: api-test web-verify ## Run every test suite

lint: api-lint web-lint ## Lint every app

# ---- apps/api (Go) -----------------------------------------------------------

api-run: ## Run the Go API with local-development defaults
	cd apps/api && \
		export DATABASE_URL="$${DATABASE_URL:-postgres://preloved:preloved@localhost:5433/preloved?sslmode=disable}" && \
		goose -dir migrations postgres "$$DATABASE_URL" up && \
		PRELOVED_ENV="$${PRELOVED_ENV:-development}" \
		OTP_ECHO="$${OTP_ECHO:-true}" \
		go run ./cmd/api

api-test: ## Test the Go API
	cd apps/api && go test ./...

api-lint: ## Vet the Go API
	cd apps/api && go vet ./...

api-tidy: ## Tidy Go module dependencies
	cd apps/api && go mod tidy

api-generate: ## Regenerate sqlc query code from migrations/ and queries/
	cd apps/api && sqlc generate

staff-promote: ## Promote an existing account: make staff-promote phone=03001234567
	@test -n "$(phone)" || { echo "phone is required"; exit 1; }
	cd apps/api && \
		DATABASE_URL="$${DATABASE_URL:-postgres://preloved:preloved@localhost:5433/preloved?sslmode=disable}" \
		go run ./cmd/staff promote-admin "$(phone)"

staff-create: ## Create an admin account: make staff-create phone=03001234567
	@test -n "$(phone)" || { echo "phone is required"; exit 1; }
	cd apps/api && \
		DATABASE_URL="$${DATABASE_URL:-postgres://preloved:preloved@localhost:5433/preloved?sslmode=disable}" \
		go run ./cmd/staff create-admin "$(phone)"

# ---- apps/web (Next.js) ------------------------------------------------------

web-dev: ## Run the Next.js dev server with local-development defaults
	cd apps/web && \
		PRELOVED_API_URL="$${PRELOVED_API_URL:-http://localhost:8080}" \
		PRELOVED_SHOW_DEV_OTP="$${PRELOVED_SHOW_DEV_OTP:-true}" \
		pnpm dev

web-build: ## Production build of the web app
	cd apps/web && pnpm build

web-lint: ## Lint the web app
	cd apps/web && pnpm lint

web-verify: ## Format check, design tokens, types, lint and unit tests
	cd apps/web && pnpm verify

# ---- apps/operations (internal React SPA) ------------------------------------

operations-dev: ## Run the internal operations portal on port 3100
	cd apps/operations && pnpm dev

operations-build: ## Build the internal operations portal
	cd apps/operations && pnpm build

operations-verify: ## Format, typecheck, lint, test and build the operations portal
	cd apps/operations && pnpm verify

operations-contract: ## Regenerate operations API types from the Go OpenAPI contract
	cd apps/operations && pnpm contract

# ---- apps/e2e (Playwright) ---------------------------------------------------
# Drives the real web app against a real api and a real Postgres. Nothing is
# stubbed, so `make up`, `make api-run` and `make web-dev` must all be running.
#
# OTP_ECHO returns the code in the API response so the flow can be completed
# without an SMS provider; the API refuses to set it outside development.
# OTP_REQUESTS_PER_IP is raised because the whole suite comes from one address,
# which is not the shape the production limit is tuned for.
# TRUSTED_PROXIES must include the local Next.js server so the API can safely use
# the browser address it forwards; see apps/e2e/README.md for the full commands.

e2e-install: ## Install the Playwright browser
	cd apps/e2e && pnpm install && pnpm install-browsers

e2e: ## Run the end-to-end suite against a running stack
	cd apps/e2e && pnpm test

# ---- database ----------------------------------------------------------------
# Goose owns the complete application schema, including listing-intake state.

migrate-up: ## Apply pending migrations
	cd apps/api && goose -dir migrations postgres "$$DATABASE_URL" up

migrate-down: ## Roll back the most recent migration
	cd apps/api && goose -dir migrations postgres "$$DATABASE_URL" down

migrate-status: ## Show migration status
	cd apps/api && goose -dir migrations postgres "$$DATABASE_URL" status

migrate-new: ## Create a migration: make migrate-new name=add_listings
	cd apps/api && goose -dir migrations create $(name) sql

# ---- contracts ---------------------------------------------------------------

contracts: ## Regenerate the TypeScript client from apps/api/openapi.yaml
	cd apps/web && pnpm exec openapi-typescript ../api/openapi.yaml -o src/lib/api/schema.ts
	cd apps/web && pnpm exec prettier --write src/lib/api/schema.ts
	@echo
	@echo "Generated apps/web/src/lib/api/schema.ts."
	@echo "Go server stubs are still hand-written in internal/httpapi/representation.go;"
	@echo "wiring oapi-codegen is tracked separately."

contracts-check: ## Fail if the committed client is stale against the contract
	@$(MAKE) contracts >/dev/null
	@git diff --quiet -- apps/web/src/lib/api/schema.ts \
		|| { echo "apps/web/src/lib/api/schema.ts is stale — run 'make contracts'"; exit 1; }

tools: ## Install pinned development tooling
	go install github.com/pressly/goose/v3/cmd/goose@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
