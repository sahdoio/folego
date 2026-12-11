# Quickstart: Hybrid development environment

Requires Go 1.26+, Node.js 20.9+ and Docker.

```bash
make go                     # .env, postgres + redis, deps, migrations, seed, API + web
```

In another terminal:

```bash
make ps                                     # folego-postgres and folego-redis are healthy
make db-status                              # both migrations applied
curl -si localhost:3000/api/health | grep -i x-request-id
make bruno                                  # 6/6
```

Rate limit in Redis — the 6th attempt in a minute is 429:

```bash
for i in 1 2 3 4 5 6; do curl -s -o /dev/null -w '%{http_code} ' -H 'Content-Type: application/json' \
  -d '{"email":"x@x.com","password":"12345678"}' localhost:3000/api/session; done; echo
make redis-shell            # then: KEYS folego:ratelimit:*
```

Hot reload: save any file under `backend/` and watch the API log `api listening` again.

Migrations:

```bash
make db-migration create_example   # writes 00003_create_example.sql (delete it afterwards)
make db-rollback && make db-migrate
make db-migration "Bad Name"       # refused
```

The API refuses to start on a schema with pending migrations: `make db-reset`, then `make api`
prints `pending migrations, run make db-migrate`.

Tests: `make test` (each test runs in its own schema of `folego_test`).
