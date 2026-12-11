<!--
Sync Impact Report
- Version: 4.0.0 → 5.0.0 (MAJOR: principle II redefined — Clean Architecture becomes modular)
- Principle II: modules/<module>/{domain,app,infra} plus a shared kernel (shared/); each module's
  facade is its composition root; limited coupling between modules (domain only); enforced by
  internal/architecture_test.go
- Previous: 3.1.0 → 4.0.0 (layered domain / app / infra; English rule made absolute)
- Templates: plan-template.md ✅ (Constitution Check reads these principles) · spec-template.md ✅ · tasks-template.md ✅
- Deferred TODOs: none
-->

# Fôlego Constitution

## Core Principles

### I. Spec before code (Spec-Driven Development)

Every feature starts as a spec in `specs/NNN-name/` (spec → plan → tasks → implement), produced with
GitHub Spec Kit. Code without a matching spec does not get in. Behaviour changes start by updating the
spec; code follows the spec, never the other way round.

### II. Modular, pragmatic Clean Architecture (NON-NEGOTIABLE)

The backend uses ports and adapters, organized in **modules** (`backend/internal/modules/<module>`)
plus a **shared kernel** (`backend/internal/shared`). Modules are not strict DDD bounded contexts.

- Each module has three layers, with dependencies pointing inwards (**infra → app → domain**):
  - **Domain**: anemic entities, pure rules, errors carrying translation keys, and the **ports**.
    Ports are interfaces for repositories and for every other external resource.
  - **App**: the **use cases**, where business rules live.
    - One action per file, with a single `Execute` method.
    - Dependencies are ports.
    - No `net/http`, SQL, drivers or user-facing text.
    - A use case never calls another use case.
  - **Infra**: the module's adapters, its PostgreSQL repositories (the only SQL) and its HTTP
    handlers.
- **Only use cases reach persistence**, always through repository ports.
- Each module's **facade** (`modules/<module>/<module>.go`) is its composition root. `cmd/*`
  assembles modules.
- Modules may be coupled through domains: a use case may use another module's entities and ports.
  It never reaches another module's use cases or adapters.
- `shared/` holds what several modules need (validation, HTTP server, PostgreSQL, i18n, rate limit)
  and never imports a module.
- `internal/architecture_test.go` enforces these rules.

In the frontend, components reach the API only through the API client module, over the same-origin
`/api/*` proxy.

### III. Standard library first

Use the Go standard library and native Next.js/React features before any dependency. A dependency
gets in only with a written justification in the feature's `research.md`.

### IV. Secure by default

- Passwords: argon2id, never stored or logged in plain text.
- Credential failures are uniform in message and timing.
- Session ids rotate on sign-in and sign-out; the database stores only token digests; cookies are
  HttpOnly + SameSite=Lax (+ Secure under HTTPS).
- Sign-in and sign-up are rate limited.
- API writes accept only `application/json`.
- API errors use `application/problem+json` and never expose internals.

### V. Testable and verifiable

Every user story is independently testable. Use cases and handlers have `go test` tests on PostgreSQL
(one throw-away schema per test); the frontend passes lint and build. Every endpoint has a `curl` walkthrough in the feature's
`quickstart.md` and a request with tests in the Bruno collection.

### VI. Simplicity (YAGNI)

Start with the smallest flow that delivers value. No abstractions, interfaces, layers or libraries
"for the future"; extra complexity is justified in the plan's Complexity Tracking table. The ports
and layers required by principle II are not speculative: they are the baseline. Anything beyond them
is.

### VII. English code, translated product

Everything in the repository — code, comments, logs, tests, docs, specs, agent docs, skills, the
Bruno collection, commits — is in English, always. Text shown to end users is never hard-coded: it
is a translation key resolved through the `en` and `pt-BR` catalogs, which always hold the same keys.

## Technical constraints

- Monorepo with two apps: `backend/` (Go, `net/http`) and `frontend/` (Next.js App Router, React,
  TypeScript). Next.js proxies `/api/*` to Go.
- Database: PostgreSQL; schema versioned only through goose SQL migrations with Up and Down.
  Redis for shared short-lived state (rate limits; later cache and queues).
- REST JSON API. Supported locales: `en` (default) and `pt-BR`.
- Hybrid local development: PostgreSQL and Redis in Docker Compose, Go and Node.js on the host;
  the `Makefile` wraps every command ([SETUP.md](../../SETUP.md)).
- AI agents: Google ADK Go behind a backend interface (defined by the first AI spec).

## Development workflow

1. `/speckit-specify` → `/speckit-clarify` (when ambiguous) → `/speckit-plan` → `/speckit-tasks` →
   `/speckit-implement`.
2. Before done: `make test` and `make lint` pass, the `quickstart.md` walkthrough ran,
   `make bruno` passes when endpoints changed, and `.agents/` reflects any architecture change.
3. Relevant decisions are also recorded in the project's Notion page.

## Governance

This constitution overrides every other practice in the project. Amendments need: a description of
the change, a version bump (MAJOR: removes or redefines a principle; MINOR: new principle or section;
PATCH: wording) and a review of the affected templates. Every `plan.md` goes through the Constitution
Check.

**Version**: 5.0.0 | **Ratified**: 2026-12-10 | **Last Amended**: 2026-12-11
