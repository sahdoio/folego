# Fôlego — development commands (spec 004).
#
# Hybrid setup: PostgreSQL and Redis run in Docker (docker-compose.yml); the Go API and the
# Next.js app run on the host with hot reload. Every target loads .env, so the API, the
# tools and the tests all see the same configuration.
#
#   make            list the targets
#   make go         first run / daily start: infra up, deps, migrations, seed, then dev

-include .env
export

# A fixed web port: next dev would otherwise move to any free port when 3000 is taken, and
# the Bruno collection (bruno/environments/local.bru) would miss it. Fails loudly if busy.
WEB_PORT ?= 3030

DC      := docker compose --file docker-compose.yml
BACKEND := cd backend &&
WEB     := cd frontend &&
BRUNO   := npx --yes @usebruno/cli@4.4.0

# Positional arguments: `make db-migration create_students`, `make test ./internal/shared/infra/i18n/...`
ARGS := $(filter-out $(firstword $(MAKECMDGOALS)),$(MAKECMDGOALS))

.DEFAULT_GOAL := help
.PHONY: help go go-hard env up down restart ps logs setup dev api web \
	db-migrate db-rollback db-status db-reset db-fresh db-seed db-migration db-shell redis-shell \
	test test-coverage lint fmt bruno tidy clean

help: ## Show this help
	@printf "\nUsage: make <target> [args]\n\n"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'
	@printf "\n"

# ---------------------------------------------------------------------------- lifecycle

go: env up setup db-migrate db-seed dev ## Start everything: infra, deps, migrations, seed, API + web

go-hard: env ## Full reset: wipe the database and Redis volumes, then `make go`
	$(DC) down --volumes
	@$(MAKE) go

env: ## Create .env from .env.example when missing
	@test -f .env || (cp .env.example .env && echo "Created .env from .env.example")

up: env ## Start PostgreSQL and Redis (waits until healthy)
	$(DC) up -d --wait

down: ## Stop the containers (data is kept)
	$(DC) down

restart: down up ## Restart the containers

ps: ## Show the containers
	$(DC) ps

logs: ## Follow the container logs
	$(DC) logs -f --tail=20

setup: ## Install Go modules and npm packages
	$(BACKEND) go mod download
	$(WEB) npm install

# ---------------------------------------------------------------------------- run

dev: db-migrate ## Run the API (hot reload) and the web app together
	@$(MAKE) -j2 api web

api: ## Run only the API, with hot reload (air)
	$(BACKEND) go tool air

web: ## Run only the web app (next dev)
	$(WEB) npm run dev -- --port $(WEB_PORT)

# ---------------------------------------------------------------------------- database

db-migrate: ## Apply pending migrations
	$(BACKEND) go run ./cmd/migrate up

db-rollback: ## Roll back the last migration
	$(BACKEND) go run ./cmd/migrate down

db-status: ## List migrations and their state
	$(BACKEND) go run ./cmd/migrate status

db-reset: ## Roll back every migration
	$(BACKEND) go run ./cmd/migrate reset

db-fresh: ## Drop everything, migrate and seed again
	$(BACKEND) go run ./cmd/migrate fresh
	@$(MAKE) db-seed

db-seed: ## Seed demo data (idempotent)
	$(BACKEND) go run ./cmd/seed

db-migration: ## Create a migration: make db-migration create_students
	$(BACKEND) go run ./cmd/migrate create $(ARGS)

db-shell: ## Open psql on the development database
	$(DC) exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

redis-shell: ## Open redis-cli
	$(DC) exec redis redis-cli

# ---------------------------------------------------------------------------- quality

# make drops a leading "./" from goal names; patsubst puts it back so go reads a package path.
test: up ## Run the backend tests: make test [./internal/modules/...]
	$(BACKEND) go test -count=1 $(or $(patsubst internal/%,./internal/%,$(ARGS)),./...)

test-coverage: up ## Run the backend tests and open the coverage report
	$(BACKEND) mkdir -p tmp && go test -count=1 -coverprofile=tmp/coverage.out ./... && go tool cover -html=tmp/coverage.out

lint: ## go vet + gofmt, then frontend lint + build (type check)
	$(BACKEND) go vet ./...
	@cd backend && unformatted="$$(gofmt -l .)" && if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi
	$(WEB) npm run lint
	$(WEB) npm run build

fmt: ## Format the Go code
	$(BACKEND) gofmt -w .

bruno: ## Run the Bruno collection against the running app (make dev)
	cd bruno && $(BRUNO) run --env local

tidy: ## Tidy go.mod / go.sum
	$(BACKEND) go mod tidy

clean: ## Remove build output (backend/tmp, frontend/.next)
	rm -rf backend/tmp frontend/.next

# Swallow positional arguments so `make test ./internal/shared/infra/i18n/...` does not look for a target.
%:
	@:
