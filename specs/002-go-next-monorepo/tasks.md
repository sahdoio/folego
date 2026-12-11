# Tasks: Go + Next.js monorepo

**Input**: spec.md, plan.md, research.md

## Phase 1: Setup

- [x] T001 Constitution (Go + Next.js stack) and agent docs updated
- [x] T002 `backend/go.mod` and `backend/cmd/api/main.go` with env config (`ADDR`, `DATABASE_PATH`, `SEED_DEMO`, `TRUST_PROXY`)
- [x] T003 [P] `frontend/` with Next.js App Router + TypeScript and the `/api/*` → `API_URL` rewrite
- [x] T004 `folego.sh` (setup, dev, api, web, test, lint, bruno) and `.gitignore`

## Phase 2: Foundational

- [x] T005 `internal/database`: `Open()`, `Migrate()` with embedded migrations and `schema_migrations`
- [x] T006 [P] `internal/httpapi`: problem+json, JSON-only, rate limit, `GET /api/health`, 404 fallback

## Phase 3: US1 — Run both apps

- [x] T007 [US1] Frontend home page with the API status (online / unavailable)

## Phase 4: US2 — Spec 001 authentication in Go

- [x] T008 [US2] Port of 001 (see `specs/001-user-auth/tasks.md`, "Go port")

## Phase 5: Polish

- [x] T009 Remove the Bootgly project (PHP code, `.bootgly/`, Bootgly rules and skills)
- [x] T010 Tests, vet, gofmt, lint and frontend build pass; 001 and 002 quickstarts run
- [x] T011 Update the project's Notion page
- [x] T012 Bruno collection in `bruno/` (health + auth) and `./folego.sh bruno`
