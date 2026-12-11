# Research: Hybrid development environment

## R1 — Hybrid: infrastructure in Docker, apps on the host

- **Decision**: Docker Compose runs PostgreSQL and Redis only; Go and Next.js run natively.
- **Rationale**: the services are what is painful to install and version; the apps are what we edit
  all day. Native processes give instant hot reload, direct debugging and `go test` without
  entering a container. On macOS, bind-mounted file watching and `node_modules` I/O inside
  containers are slow and unreliable.
- **Alternatives**: everything in Docker (`docker compose watch`, bind mounts + air) — works, but
  slower and with more moving parts for no gain while there is one developer setup.

## R2 — PostgreSQL driver: `github.com/jackc/pgx/v5` (through `database/sql`)

- **Gap in the standard library**: Go ships `database/sql` but no driver.
- **Why pgx**: the most used and maintained pure-Go PostgreSQL driver; `lib/pq` is in maintenance
  mode and recommends pgx. Used through its `stdlib` adapter, so `queries` keep `*sql.DB` and the
  layers do not change.
- Unique-violation detection uses `pgconn.PgError` with SQLSTATE `23505` (no `pgerrcode` module).

## R3 — Migrations: `github.com/pressly/goose/v3`

- **Gap**: the hand-written runner only applied forward; we need down migrations, status, reset and
  a generator.
- **Why goose**: plain SQL files with `-- +goose Up` / `-- +goose Down`, works with `embed.FS` and
  `*sql.DB`, and its `Provider` API has no global state (safe in parallel tests). Mature (since 2012)
  and widely used.
- **How**: a library inside our own `cmd/migrate` (up, down, status, reset, fresh, create) rather
  than the goose CLI, which would pull every database driver into `go.mod`.
- **Alternatives**: `golang-migrate` (separate up/down files, global driver registry), Atlas
  (declarative, heavier, commercial features).

## R4 — Redis client: `github.com/redis/go-redis/v9`

- **Gap**: no Redis client in the standard library.
- **Why**: the official client maintained by Redis. First use: the rate limiter, so every API
  process shares one budget (the in-memory limiter broke with more than one instance).
- **Design**: fixed window with one Lua script (`INCR` + `PTTL` + `PEXPIRE`), atomic in a single
  round trip. Fails open: a Redis outage logs an error and lets requests through instead of
  blocking sign-in.

## R5 — Hot reload: `github.com/air-verse/air` as a Go tool

- **Gap**: `go run` does not watch files.
- **Why**: the most used Go reloader. Pinned with Go 1.24+'s `tool` directive in `go.mod`
  (`go get -tool`), run with `go tool air`: no global install, same version for everyone, and it is
  not linked into the API binary.

## R6 — Middlewares stay on `net/http`

- **Decision**: no router or middleware library (chi, echo, gin). Go 1.22+ `ServeMux` has method and
  wildcard patterns; middlewares are `func(http.Handler) http.Handler`.
- Global chain: `requestID → logRequests → recoverPanics → mux`; per route: `requireJSON`,
  `throttle`. Logs use `log/slog`.

## R7 — Test isolation

- **Decision**: a `folego_test` database (created by `docker/postgres/init`) and one throw-away
  schema per test (`search_path` in the connection URL), migrated with goose and dropped on cleanup.
- **Alternatives**: transactions rolled back per test (breaks code that opens its own
  transactions), testcontainers (a container per run: slow, more dependencies).

## R8 — Makefile

- **Decision**: a Makefile modelled on the user's other projects (`go`, `go-hard`, `up`, `down`,
  `db-*`, `help` from `##` comments, positional arguments), without the Laravel commands. It loads
  `.env` with `-include .env` + `export`, so no dotenv library is needed in Go.
- Written for GNU Make 3.81 (the macOS default): no `.ONESHELL`, no newer functions.
- `make dev` runs the API and the web app with `make -j2`; Ctrl+C stops both.
