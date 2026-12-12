# Fôlego principles

These principles win over every other practice in the project.

## Core principles

### I. Spec before code (Spec-Driven Development)

Every feature starts as a **spec issue** in `sahdoio/folego` (label `spec`), tracked in the
[Folego GitHub Project](https://github.com/users/sahdoio/projects/8): spec → plan → tasks →
implement, all in the issue. Code without a matching spec does not get in. Behaviour changes start by
updating the spec issue; code follows the spec, never the other way round.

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
gets in only with a written justification in the spec issue's Research section.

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
(one throw-away schema per test); the frontend passes lint and build. Every endpoint has a `curl`
walkthrough in the spec issue's Quickstart section and a request with tests in the Bruno
collection.

### VI. Simplicity (YAGNI)

Start with the smallest flow that delivers value. No abstractions, interfaces, layers or libraries
"for the future"; extra complexity is justified in the spec issue's Plan section. The ports
and layers required by principle II are not speculative: they are the baseline. Anything beyond them
is.

### VII. English code, translated product

Everything in the repository — code, comments, logs, tests, docs, agent docs, skills, the Bruno
collection, commits — and on GitHub — spec issues, pull requests, the project — is in English,
always. Text shown to end users is never hard-coded: it
is a translation key resolved through the `en` and `pt-BR` catalogs, which always hold the same keys.

## Technical constraints

- Monorepo with two apps: `backend/` (Go, `net/http`) and `frontend/` (Next.js App Router, React,
  TypeScript). Next.js proxies `/api/*` to Go.
- Database: PostgreSQL; schema versioned only through goose SQL migrations with Up and Down.
  Redis for shared short-lived state (rate limits; later cache and queues).
- REST JSON API. Supported locales: `en` (default) and `pt-BR`.
- Hybrid local development: PostgreSQL and Redis in Docker Compose, Go and Node.js on the host;
  the `Makefile` wraps every command ([SETUP.md](../SETUP.md)).
- AI agents: Google ADK Go behind a backend interface (defined by the first AI spec).

## Development workflow

1. Open a spec issue (title `Spec NNN: <feature>`, label `spec`) from the **Spec** template
   (`.github/ISSUE_TEMPLATE/spec.md`) and add it to the project as Todo. Clarify open questions in
   the issue, then add the Plan, Research (when a dependency or a choice needs it), Quickstart and
   Tasks sections. Skill: `folego-spec`.
2. Move it to In Progress, work on a branch, and open a pull request that says `Closes #N`.
3. Before done: `make test` and `make lint` pass, the Quickstart ran, `make bruno` passes when
   endpoints changed, the living docs (`docs/api/`, `docs/data-model.md`) and `.agents/` reflect
   the change. Merging closes the issue and the project moves it to Done.
4. Relevant decisions are also recorded in the project's Notion page.

## Governance

Amendments go through a pull request that states the change and why, and bump the version (MAJOR:
removes or redefines a principle; MINOR: new principle or section; PATCH: wording).

**Version**: 6.0.0 (principle I: specs move from Spec Kit to GitHub Projects) | **Ratified**:
2026-12-10 | **Last Amended**: 2026-12-11
