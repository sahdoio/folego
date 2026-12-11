# Data model: PostgreSQL

Migrations live in `backend/internal/shared/infra/postgres/migrations/` (goose, Up and Down sections). goose
records applied versions in `goose_db_version`.

## `users` — `00001_create_users.sql`

| Column | Type | Notes |
|--------|------|-------|
| `id` | `BIGINT GENERATED ALWAYS AS IDENTITY` | primary key |
| `name` | `TEXT NOT NULL DEFAULT ''` | |
| `email` | `TEXT NOT NULL UNIQUE` | normalized (trimmed, lower case) by `RegisterUser` |
| `password` | `TEXT NOT NULL` | argon2id PHC string |
| `email_verified_at` | `TIMESTAMPTZ NULL` | reserved |
| `created_at` | `TIMESTAMPTZ NOT NULL DEFAULT now()` | API returns it as RFC 3339 UTC |

## `sessions` — `00002_create_sessions.sql`

| Column | Type | Notes |
|--------|------|-------|
| `token_hash` | `TEXT` | primary key; SHA-256 hex of the cookie token |
| `user_id` | `BIGINT NOT NULL` | `REFERENCES users (id) ON DELETE CASCADE`, indexed |
| `expires_at` | `TIMESTAMPTZ NOT NULL` | indexed; expired rows swept on each new session |
| `created_at` | `TIMESTAMPTZ NOT NULL DEFAULT now()` | |

## Redis keys

| Key | Value | TTL |
|-----|-------|-----|
| `folego:ratelimit:<scope>:<client-ip>` | hit counter (`login`, `register`) | the window (1 min / 10 min) |
