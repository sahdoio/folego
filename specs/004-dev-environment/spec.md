# Feature Specification: Hybrid development environment on PostgreSQL and Redis

**Feature Branch**: `002-go-next-monorepo` (same branch as the stack migration)

**Created**: 2026-12-11

**Status**: Implemented

**Input**: User description: "SQLite — we should be using Postgres. Go hybrid: Docker only for the
database, Redis and the like; Go and Next run locally. I want a Makefile that orchestrates what is
local and what is not, following the Makefiles of my other projects (without the Laravel parts).
Set up migrations and middleware from now on. Document my setup."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - One command to a running environment (Priority: P1)

A developer with Go, Node.js and Docker installed clones the repository and gets the database,
Redis, the API and the web app running, migrated and seeded, with one command.

**Independent Test**: on a clean checkout, `make go` ends with the API and the web app serving and
the demo account able to sign in.

**Acceptance Scenarios**:

1. **Given** no `.env`, **When** `make go` runs, **Then** `.env` is created from `.env.example`,
   PostgreSQL and Redis start and report healthy, dependencies install, migrations apply, the demo
   account is seeded, and the API and the web app start.
2. **Given** a running environment, **When** `make go-hard` runs, **Then** the database and Redis
   volumes are wiped and the environment comes back from zero.
3. **Given** `make` with no target, **Then** every target is listed with a one-line description.

---

### User Story 2 - Hot reload for the API and the web app (Priority: P1)

A developer saves a Go file and the API restarts with the change; saving a React file updates the
page, with no container rebuild.

**Independent Test**: with `make dev` running, change a Go file: the API logs a new start within
seconds.

---

### User Story 3 - Versioned schema with up and down migrations (Priority: P1)

A developer creates, applies, inspects and rolls back migrations from the Makefile.

**Acceptance Scenarios**:

1. **Given** `make db-migration create_students`, **Then** a new numbered file with `Up` and `Down`
   sections appears in `backend/internal/shared/infra/postgres/migrations/`; a name that is not snake_case is
   refused.
2. `make db-migrate`, `db-rollback`, `db-status`, `db-reset` and `db-fresh` apply, undo one, list,
   undo all, and rebuild the schema.
3. **Given** pending migrations, **When** the API starts, **Then** it refuses to start and says to run
   `make db-migrate`.

---

### User Story 4 - Shared rate limit and request tracing (Priority: P2)

Sign-in and sign-up budgets hold across every API process, and every request can be traced in the
logs.

**Acceptance Scenarios**:

1. **Given** more than 5 sign-in attempts per minute from one client, **Then** the 6th answers 429,
   with the counter stored in Redis.
2. **Given** Redis is down, **Then** requests still pass (fail open) and the failure is logged.
3. **Given** any request, **Then** the response carries `X-Request-ID` and the API logs one line with
   method, path, status, duration and request id — never the query string, headers or body.
4. **Given** a handler panics, **Then** the client receives a generic 500 problem and the panic is
   logged with its stack.

### Edge Cases

- Ports 5432 and 6379 are often taken by other projects' containers: the host ports default to
  5433 and 6380 and are configurable in `.env`.
- Tests need the infrastructure: `make test` starts it; without `TEST_DATABASE_URL` the database
  tests fail with a message pointing at `make test`.
- Tests never share rows: each one gets its own throw-away schema in the `folego_test` database.

## Requirements *(mandatory)*

- **FR-001**: The API stores its data in PostgreSQL; SQLite is removed.
- **FR-002**: `docker-compose.yml` runs only infrastructure (PostgreSQL, Redis) with health checks
  and named volumes; the API and the web app run on the host.
- **FR-003**: Configuration lives in `.env` (git-ignored), created from `.env.example`; the Makefile
  loads it for every target.
- **FR-004**: A `Makefile` replaces `folego.sh` and covers lifecycle (`go`, `go-hard`, `up`, `down`,
  `logs`, `setup`), running (`dev`, `api`, `web`), database (`db-*`, `db-shell`, `redis-shell`) and
  quality (`test`, `lint`, `fmt`, `bruno`).
- **FR-005**: Migrations are versioned SQL files with Up and Down sections, embedded in the binary,
  applied explicitly (never on API start-up).
- **FR-006**: Seeding is a separate, idempotent command; the API no longer seeds.
- **FR-007**: The API hot-reloads in development.
- **FR-008**: Rate limiting is stored in Redis; global middlewares add request ids, access logs and
  panic recovery.
- **FR-009**: `SETUP.md` documents the setup, the commands and how Go dependencies work.

## Success Criteria *(mandatory)*

- **SC-001**: From a clean checkout, `make go` reaches a working sign-in with no manual step.
- **SC-002**: `make test`, `make lint` and `make bruno` pass against PostgreSQL and Redis.
- **SC-003**: A Go change is live in under 5 seconds without restarting anything by hand.

## Assumptions

- Developers have Go 1.26+, Node.js 20.9+ and Docker (Docker Desktop or OrbStack) installed.
- Object storage for media (MinIO/S3) joins the compose file with the media feature, not now.
- Production images (Dockerfiles) come with the deploy spec.
