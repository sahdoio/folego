# Tasks: Hybrid development environment

- [x] T001 `docker-compose.yml` (postgres 18, redis 8, health checks, volumes), `docker/postgres/init`, `.env.example`, `.gitignore`
- [x] T002 Dependencies: pgx, goose, go-redis; air as a `go tool` (research.md R2–R5)
- [x] T003 `internal/database`: pgx pool, goose provider, `RequireMigrated`; migrations rewritten for PostgreSQL with Down sections
- [x] T004 `databasetest`: one migrated schema per test; migration up/down/up test
- [x] T005 `queries/auth`: `$n` placeholders, `RETURNING id`, `TIMESTAMPTZ`, SQLSTATE 23505 → `ErrDuplicate`
- [x] T006 `services/ratelimit`: `Limiter`, Redis (Lua fixed window) and Memory, shared tests
- [x] T007 `httpapi`: `requestID`, `logRequests`, `recoverPanics`; `throttle` over `Limiter`, fail open; tests
- [x] T008 `cmd/api` (no migrate/seed, Redis required), `cmd/migrate`, `cmd/seed`
- [x] T009 `Makefile` replaces `folego.sh`; `backend/.air.toml`
- [x] T010 [P] `SETUP.md`; `AGENTS.md`, `.agents/`, constitution, specs 001–003 and Bruno updated
- [x] T011 `make test`, `make lint`, `make bruno`, this quickstart and Notion log
