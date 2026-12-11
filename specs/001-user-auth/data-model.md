# Data Model: User authentication

PostgreSQL since spec 004 (goose migrations with Up and Down; see `specs/004-dev-environment/data-model.md`).

## Table `users` — `backend/internal/shared/infra/postgres/migrations/00001_create_users.sql`

| Column | Type | Rules |
|--------|------|-------|
| `id` | BIGINT, PK, `GENERATED ALWAYS AS IDENTITY` | — |
| `name` | TEXT, NOT NULL, default `''` | 1–120 characters after trimming (validated in the use case) |
| `email` | TEXT, NOT NULL, **UNIQUE** | Trimmed + lowercased before storing/comparing; valid email format |
| `password` | TEXT, NOT NULL | argon2id hash only (PHC format) |
| `email_verified_at` | TIMESTAMPTZ, NULL | Always `NULL` in this feature |
| `created_at` | TIMESTAMPTZ, default `now()` | Returned by the API as RFC 3339 UTC (`2026-12-10T17:00:00Z`) |

## Table `sessions` — `00002_create_sessions.sql`

| Column | Type | Rules |
|--------|------|-------|
| `token_hash` | TEXT, PK | SHA-256 (hex) of the cookie token; the token itself is never stored |
| `user_id` | BIGINT, NOT NULL, FK → `users.id` ON DELETE CASCADE | — |
| `expires_at` | TIMESTAMPTZ, NOT NULL | Creation + 30 days |
| `created_at` | TEXT, default `CURRENT_TIMESTAMP` | — |

## Entity `User` (read-only)

`ID int64`, `Name string`, `Email string`, `CreatedAt string`. The password never enters it.

## Validation (use cases `RegisterUser` and `LogIn`)

| Field | Rules | Key |
|-------|-------|-----|
| `name` | required, 1–120 | `auth.name_required` / `auth.name_too_long` |
| `email` | required, valid email | `auth.email_invalid` |
| `password` | ≥ 8 characters | `auth.password_too_short` |
| `password_confirmation` | equals `password` | `auth.password_confirmation_mismatch` |

Sign-in: empty `email` → `auth.email_required`; empty `password` → `auth.password_required`.
Texts per locale: `specs/003-i18n/contracts/problem.md`.

## Development seed

Account `demo@folego.app` / `folego123`, name "Demo Account", created by `make db-seed` (part of
`make go`) only if it does not exist.
