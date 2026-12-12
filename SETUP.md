# Development setup

Fôlego runs **hybrid**: the infrastructure (PostgreSQL, Redis) runs in Docker, the apps (Go API,
Next.js web app) run directly on your machine with hot reload. A `Makefile` drives both.

```
┌──────────── your machine ─────────────┐      ┌──────── Docker (docker-compose.yml) ────────┐
│ Next.js  :3030  (next dev, HMR)       │      │ folego-postgres  host :5433 → 5432          │
│   └─ /api/* ──► Go API :8090 (air) ───┼─────►│ folego-redis     host :6380 → 6379          │
└───────────────────────────────────────┘      └─────────────────────────────────────────────┘
```

Why hybrid: the services are what is painful to install and keep at the right version, so Docker
owns them; the apps are what you edit all day, so they run natively — instant reload, a debugger
that just attaches, `go test` without entering a container. Rationale in
[spec 004](https://github.com/sahdoio/folego/issues/9) (Research).

## 1. Install once

| Tool | Version | macOS |
|------|---------|-------|
| Go | 1.26+ | `brew install go` |
| Node.js | 20.9+ | `brew install node` (or nvm / fnm) |
| Docker | Compose v2 | OrbStack or Docker Desktop |
| make | any | ships with Xcode Command Line Tools |

Everything else (Go modules, npm packages, air, goose) is installed by the project itself.

## 2. First run

```bash
make go
```

That one command:

1. creates `.env` from `.env.example` (only if missing);
2. starts PostgreSQL and Redis and waits until both are healthy;
3. downloads Go modules and installs npm packages;
4. applies the migrations and seeds the demo account;
5. starts the API (hot reload) and the web app.

Open http://localhost:3030 and sign in with **demo@folego.app / folego123**. Ctrl+C stops the apps;
the containers keep running (`make down` stops them).

Day to day, `make go` again is fine (every step is idempotent), or just `make up` + `make dev`.

## 3. Commands

Run `make` to list them all.

| Area | Command | What it does |
|------|---------|--------------|
| Lifecycle | `make go` | Everything, from zero to running |
| | `make go-hard` | Wipes the database and Redis volumes, then `make go` |
| | `make up` / `make down` | Start / stop the containers (data is kept) |
| | `make ps` / `make logs` | Container status / follow their logs |
| | `make setup` | Go modules + npm packages |
| Run | `make dev` | Migrate, then API + web app together |
| | `make api` / `make web` | Only one of them |
| Database | `make db-migrate` | Apply pending migrations |
| | `make db-rollback` | Undo the last migration |
| | `make db-status` | List migrations and whether each is applied |
| | `make db-reset` | Undo every migration |
| | `make db-fresh` | Drop everything, migrate and seed again |
| | `make db-seed` | Demo data (idempotent) |
| | `make db-migration create_students` | New migration file |
| | `make db-shell` / `make redis-shell` | `psql` / `redis-cli` inside the containers |
| Quality | `make test` | Backend tests (starts the infra first); `make test ./internal/shared/infra/i18n/...` for one package |
| | `make test-coverage` | Tests + HTML coverage report |
| | `make lint` | `go vet`, `gofmt`, ESLint and the Next.js build (type check) |
| | `make fmt` | `gofmt -w` |
| | `make bruno` | Bruno collection against the running app |
| | `make tidy` / `make clean` | `go mod tidy` / remove build output |

## 4. Configuration (`.env`)

`.env` is git-ignored; `.env.example` is the template. The Makefile loads `.env` for every target
(`-include .env` + `export`), so the API, the migrate/seed commands, the tests and Next.js all see the
same values. Values must not contain `$` (make would expand it).

| Variable | Default | Used by |
|----------|---------|---------|
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `folego` | containers |
| `POSTGRES_PORT` / `REDIS_PORT` | `5433` / `6380` | host ports (5432/6379 are often taken by other projects) |
| `ADDR` | `:8090` | API listen address |
| `DATABASE_URL` | `postgres://folego:folego@localhost:5433/folego?sslmode=disable` | API, migrate, seed |
| `REDIS_URL` | `redis://localhost:6380/0` | API |
| `TRUST_PROXY` | `0` | `1` only behind a reverse proxy that appends to `X-Forwarded-For` |
| `TEST_DATABASE_URL` | `…/folego_test` | tests |
| `TEST_REDIS_URL` | `redis://localhost:6380/1` | tests |
| `WEB_PORT` | `3030` | web app port; the Bruno `local` environment points here |
| `API_URL` | `http://localhost:8090` | Next.js `/api/*` proxy |

One-off override without editing `.env`: `make dev ADDR=:18090 API_URL=http://localhost:18090`.

## 5. Migrations

Migrations are SQL files in `backend/internal/shared/infra/postgres/migrations/`, managed by
[goose](https://github.com/pressly/goose) through our own `cmd/migrate`:

```bash
make db-migration create_students
# → backend/internal/shared/infra/postgres/migrations/00003_create_students.sql
```

```sql
-- +goose Up
CREATE TABLE students (...);

-- +goose Down
DROP TABLE students;
```

- Every migration has a working **Down** (a test migrates up, down to zero and up again).
- They are embedded in the API binary and applied **explicitly** (`make db-migrate`; `make dev` and
  `make go` do it for you). The API refuses to start while one is pending.
- Never edit a migration that already ran outside your machine; write a new one.
- Seeds live in `backend/cmd/seed` and go through the use cases (passwords get hashed, rules apply).

## 6. Tests

`make test` starts the containers and runs `go test ./...`. Tests use real PostgreSQL and Redis:
each test gets its own throw-away schema inside the `folego_test` database (created by
`docker/postgres/init` the first time the volume starts), so tests never see each other's rows.
Running `go test` from an IDE works too if it has `TEST_DATABASE_URL` and `TEST_REDIS_URL` set.

## 7. Go dependencies: modules

Go has its dependency manager built in, **Go modules**; there is no separate tool like Composer or
npm.

| File / command | Composer / npm equivalent | What it is |
|----------------|---------------------------|------------|
| `backend/go.mod` | `composer.json` / `package.json` | Module name, Go version, direct dependencies (`require`) and dev tools (`tool`) |
| `backend/go.sum` | lock-file checksums | Hash of every module version. Go refuses code that does not match |
| `go get github.com/x/y@v1.2.3` | `composer require` | Add or upgrade a dependency |
| `go get -tool github.com/x/y` | `require-dev` for a CLI | Pin a dev tool, run with `go tool y` (that is how `air` works) |
| `go mod tidy` (`make tidy`) | — | Add what the code imports and drop what it no longer uses |
| `go mod download` (`make setup`) | `composer install` | Fill the local module cache |

How it differs:

- **No `vendor/` or `node_modules/` in the project.** Modules go to a shared cache
  (`$(go env GOMODCACHE)`, usually `~/go/pkg/mod`) and are compiled into the binary.
- **The import path is the package's address** (`github.com/redis/go-redis/v9`). A major version
  above 1 is part of the path (`/v9`), so two majors can live side by side.
- **Reproducible without a lock file:** Go picks the *minimum* version that satisfies every
  `require` (Minimal Version Selection), never "the latest that matches", and `go.sum` plus the
  public checksum database (`sum.golang.org`) detect any tampered download.
- `// indirect` in `go.mod` marks dependencies of dependencies.

Our dependencies (each justified in a spec issue's Research section):

| Module | For |
|--------|-----|
| `github.com/jackc/pgx/v5` | PostgreSQL driver (used through `database/sql`) |
| `github.com/pressly/goose/v3` | Migrations (up, down, status, create) |
| `github.com/redis/go-redis/v9` | Redis client (rate limiting) |
| `golang.org/x/crypto` | argon2id password hashing |
| `github.com/air-verse/air` (tool) | Hot reload in development; not part of the API binary |

The HTTP server, router, middlewares, JSON, logging (`log/slog`) and tests come from the standard
library.

## 8. Troubleshooting

- **Port already in use** (`5433`, `6380`, `8090`, `3030`): change it in `.env`, or find the owner
  with `lsof -nP -iTCP:8090 -sTCP:LISTEN`. (The old Bootgly container `folego` used `:8090`;
  remove it with `docker rm -f folego`.)
- **`pending migrations, run make db-migrate`**: exactly that.
- **`TEST_DATABASE_URL is not set`**: run the tests through `make test`.
- **`folego_test` does not exist**: the init script only runs on a new volume; `make go-hard`, or
  `make db-shell` and `CREATE DATABASE folego_test;`.
- **Start from scratch**: `make go-hard`.
