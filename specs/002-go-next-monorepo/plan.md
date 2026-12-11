# Implementation Plan: Go + Next.js monorepo

**Branch**: `002-go-next-monorepo` | **Date**: 2026-12-11 | **Spec**: [spec.md](./spec.md)

## Summary

Replaces the Bootgly project with two apps: `backend/` (Go, `net/http`, SQLite) and `frontend/`
(Next.js App Router). Next.js forwards `/api/*` to the API. Spec 001's authentication is ported to Go
without changing the contract.

## Technical Context

**Language/Version**: Go 1.26+ · TypeScript / Node.js 20.9+

**Primary Dependencies**: backend `modernc.org/sqlite`, `golang.org/x/crypto` (see
[research.md](./research.md)); frontend `next`, `react`

**Storage**: SQLite (`backend/data/folego.sqlite`), schema through embedded SQL migrations

**Testing**: `go test` (in-memory SQLite, `httptest`) · ESLint + Next.js build · `curl` walkthrough ·
Bruno

**Target Platform**: macOS/Linux locally; production to be decided

**Project Type**: web (backend + frontend)

**Constraints**: one API process (SQLite + in-memory rate limit)

## Constitution Check

| Principle (v3.0.0) | How the plan complies | Status |
|--------------------|-----------------------|--------|
| I. Spec first | spec 002 before the migration | ✅ |
| II. Modular Clean Architecture | `modules/<m>/{domain,app,infra}` + `shared/` (layout revised on 2026-12-11, constitution 5.0.0) | ✅ |
| III. Standard library first | 2 Go dependencies, justified in R3 and R5 | ✅ |
| IV. Secure by default | argon2id, uniform timing, hashed and rotating sessions, rate limit, problem+json, JSON-only | ✅ |
| V. Testable | use case and handler tests + quickstart + Bruno | ✅ |
| VI. Simplicity | no web framework, no ORM, minimal migration runner | ✅ |
| VII. English code, translated product | see spec 003 | ✅ |

## Project Structure

```text
backend/
├── go.mod                       # module github.com/sahdoio/folego/backend
├── cmd/api/main.go              # env config, database, migrations, seed, wiring, server
└── internal/
    ├── modules/<m>/             # facade + domain (entities, ports) / app (use cases) / infra (adapters)
    └── shared/                  # validation, httpserver, postgres (+ migrations), i18n, ratelimit
frontend/
├── next.config.ts               # /api/* rewrite → API_URL
├── proxy.ts                     # locale redirect (spec 003)
├── app/[lang]/                  # layout + home page with the API status
└── package.json
bruno/                           # API collection (R11)
folego.sh                        # setup | dev | api | web | test | lint | bruno
```

**Structure Decision**: layer first, then domain; dependencies point down only
(`.agents/architecture/backend.md`).

## Complexity Tracking

None.
