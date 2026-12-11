# Implementation Plan: Hybrid development environment

**Spec**: [spec.md](spec.md) · **Research**: [research.md](research.md)

## Technical context

- Go 1.26+, `net/http`, `database/sql` + pgx, goose, go-redis, air (tool).
- PostgreSQL 18 and Redis 8 (alpine images) in Docker Compose; host ports 5433 and 6380.
- Next.js unchanged; it reads `API_URL` from the environment the Makefile exports.

## Structure

```
.
├── Makefile                      # every command (replaces folego.sh)
├── docker-compose.yml            # postgres + redis only
├── docker/postgres/init/         # creates the folego_test database on first start
├── .env.example                  # copied to .env (git-ignored)
├── SETUP.md                      # developer setup guide
└── backend/
    ├── .air.toml                 # hot reload
    ├── cmd/
    │   ├── api/                  # server: requires a migrated database and Redis
    │   ├── migrate/              # up | down | status | reset | fresh | create NAME
    │   └── seed/                 # idempotent demo data
    └── internal/
        └── shared/infra/
            ├── postgres/         # Open (pgx pool), Migrator/Migrate/RequireMigrated (goose)
            │   ├── migrations/   # 00001_create_users.sql, 00002_create_sessions.sql
            │   └── postgrestest/ # per-test schema
            ├── httpserver/middleware.go # requestID, logRequests, recoverPanics, requireJSON, throttle
            └── ratelimit/        # Limiter: Redis (runtime), Memory (tests)
```

## Constitution check

- Principle II: the SQL stays in the PostgreSQL adapters; `ratelimit` keeps a third-party client
  behind our own type inside infra. Paths follow the modular layout adopted on 2026-12-11
  (constitution 5.0.0).
- Dependencies: each new module is justified in research.md (R2–R5).
- Security: placeholders become `$1…`; access logs exclude query strings, headers and bodies;
  local container credentials exist only in `.env.example`.
