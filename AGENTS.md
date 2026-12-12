# Fôlego — agent guide

Web app for personal trainers and their students: the trainer prescribes workouts, the student runs
them (media, timer, editable load) and the history shows what was planned and what was done.

Monorepo: **backend in Go** (`net/http`, PostgreSQL, Redis) and **frontend in Next.js** (App Router, React,
TypeScript), built with **Spec-Driven Development**: each feature is a spec issue in the
[Fôlego GitHub Project](https://github.com/users/sahdoio/projects/8) (skill `folego-spec`).

## Layout

| Path | What lives there |
|------|------------------|
| `backend/` | REST API — see [architecture/backend.md](.agents/architecture/backend.md) |
| `frontend/` | Web app — see [architecture/frontend.md](.agents/architecture/frontend.md) |
| `Makefile`, `docker-compose.yml`, `.env.example` | Dev commands and local infrastructure — see [SETUP.md](SETUP.md) |
| `bruno/` | [Bruno](https://www.usebruno.com) collection with every endpoint |
| [GitHub Project](https://github.com/users/sahdoio/projects/8) | Specs: one issue per feature (label `spec`) with spec, plan, research, quickstart and tasks |
| `.agents/principles.md` | Project principles — they win over everything else |
| `.agents/rules/` | Rules every change follows |
| `.agents/architecture/` | How each app is structured and why |
| `docs/` | Human guides (start with [backend-architecture.md](docs/backend-architecture.md)), API contracts (`docs/api/`) and the data model |
| `.agents/skills/` | Project skills (linked from `.claude/skills/`) |

## Running

Hybrid setup: PostgreSQL and Redis in Docker, the API and the web app on the host with hot
reload. Requirements: Go 1.26+, Node.js 20.9+ and Docker. The full guide is [SETUP.md](SETUP.md).

```bash
make                # list every target
make go             # .env, postgres + redis, deps, migrations, seed, API + web (demo: demo@folego.app / folego123)
make dev            # API (:8090, hot reload) + web app (http://localhost:3030)
make test           # backend tests (starts the infrastructure)
make lint           # go vet + gofmt, frontend lint + build
make bruno          # run the Bruno collection against the running app
make db-migration create_students   # new migration; then make db-migrate / db-rollback / db-status
```

Configuration lives in `.env` (from `.env.example`), loaded by every make target: `ADDR`,
`DATABASE_URL`, `REDIS_URL`, `TRUST_PROXY` (`1` only behind a reverse proxy that appends to
`X-Forwarded-For`), `TEST_DATABASE_URL`, `TEST_REDIS_URL`, and `API_URL` for the web app.
The API refuses to start with pending migrations, and never migrates or seeds by itself.

## Non-negotiables at a glance

- **English everywhere**: code, comments, tests, docs, specs, agent docs, skills, Bruno, commits.
  Portuguese only in the `pt-BR` translation catalogs ([language.md](.agents/rules/language.md)).
- **Backend: modular, pragmatic Clean Architecture** (ports and adapters).
  - Code lives in `modules/<module>/{domain,app,infra}` plus a shared kernel in `shared/`.
  - Inside a module, dependencies point inwards: `domain` ← `app` ← `infra`.
  - Business rules live in **use cases**: one `Execute` per file, in `modules/<module>/app`.
  - The domain is anemic.
  - Only use cases reach persistence, and only through **repository ports** declared in the domain
    and implemented in `infra`.
  - Every other external resource is inverted the same way.
  - Modules are not strict bounded contexts: a use case may use another module's domain, never
    its use cases or adapters.
  - Details in [architecture.md](.agents/rules/architecture.md).
- **Spec first** (a spec issue in the GitHub Project) and **tests on real PostgreSQL**.

Skill: `folego-feature` walks through adding a backend module or feature across the layers.

## Principles

@.agents/principles.md

## Rules (read all of them before changing anything)

@.agents/rules/language.md
@.agents/rules/architecture.md
@.agents/rules/workflow.md
@.agents/rules/security.md
@.agents/rules/testing.md

## Architecture

@.agents/architecture/overview.md
@.agents/architecture/backend.md
@.agents/architecture/frontend.md
@.agents/architecture/i18n.md
