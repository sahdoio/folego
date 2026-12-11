# Implementation Plan: User authentication (sign-up, sign-in and session)

**Branch**: `001-user-auth` (Go port in `002-go-next-monorepo`) | **Date**: 2026-12-10, revised 2026-12-11 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-user-auth/spec.md`

> The first implementation was in PHP/Bootgly. After the stack change (spec 002) the feature was
> ported to Go without changing the contract, and reorganized into the layers of constitution v3.0.0.

## Summary

Cookie-session JSON API: create an account (`POST /api/users`), sign in/out (`POST`/`DELETE
/api/session`) and read the signed-in account (`GET /api/session`). Layered — HTTP handler → use case
→ queries — on the Go standard library, with argon2id from `golang.org/x/crypto` and SQLite through
`modernc.org/sqlite` (see [research.md](./research.md)).

## Technical Context

**Language/Version**: Go 1.26+

**Primary Dependencies**: `net/http`, `database/sql`; `golang.org/x/crypto/argon2`; `modernc.org/sqlite`

**Storage**: SQLite (`backend/data/folego.sqlite`), schema through embedded SQL migrations

**Testing**: `go test` on in-memory SQLite (use cases, and handlers through `httptest`) + the `curl`
walkthrough in [quickstart.md](./quickstart.md) + the Bruno collection (`bruno/Auth/`)

**Target Platform**: macOS/Linux

**Project Type**: web service (REST JSON API) behind the Next.js web app proxy

**Performance Goals**: < 1 s per local request (SC-004); argon2id dominates (~50–150 ms)

**Constraints**: one API process (SQLite + in-memory rate limit); 30-day sessions

**Scale/Scope**: MVP — tens of users; 4 endpoints

## Constitution Check

| Principle (v3.0.0) | How the plan complies | Status |
|--------------------|-----------------------|--------|
| I. Spec first | spec → plan → tasks in `specs/001-user-auth/`; the port is covered by spec 002 | ✅ |
| II. Modular Clean Architecture | module `auth`: `infra/httpapi` → `app` (use cases) → ports in `domain`, implemented by `infra/postgres`, `infra/password`, `infra/token`; wired by the facade | ✅ |
| III. Standard library first | 2 dependencies, justified in research R1 and R3 | ✅ |
| IV. Secure by default | argon2id, uniform failure and timing, hashed and rotating sessions, rate limit, problem+json, JSON-only | ✅ |
| V. Testable | `go test` of use cases and handlers + quickstart + Bruno | ✅ |
| VI. Simplicity | no roles, no API tokens, no email; no web framework, no ORM | ✅ |
| VII. English code, translated product | keys in use cases, en/pt-BR catalogs (spec 003) | ✅ |

## Project Structure

```text
backend/
├── cmd/{api,migrate,seed}/              # processes; build modules through their facades
└── internal/
    ├── modules/auth/
    │   ├── auth.go                      # facade: Deps(db), New(db), FromDeps, Routes
    │   ├── domain/
    │   │   ├── auth.go                  # SessionTTL, ErrEmailTaken, ErrInvalidCredentials
    │   │   ├── user.go                  # User, NewUser, Credentials, NormalizeEmail, ValidEmail
    │   │   ├── session.go               # Session, StoredSession
    │   │   └── ports.go                 # UserRepository, SessionRepository, PasswordHasher, TokenGenerator
    │   ├── app/
    │   │   ├── auth.go                  # Deps, UseCases, New(deps)
    │   │   ├── register_user.go         # RegisterUser.Execute
    │   │   ├── log_in.go                # LogIn.Execute
    │   │   ├── start_session.go         # StartSession.Execute
    │   │   ├── end_session.go           # EndSession.Execute
    │   │   ├── current_user.go          # CurrentUser.Execute
    │   │   └── *_test.go                # package app_test, real PostgreSQL
    │   └── infra/
    │       ├── postgres/                # Users, Sessions (repository adapters, the only SQL)
    │       ├── httpapi/                 # handlers, Routes, FOLEGOSID cookie, error mapping
    │       ├── password/                # argon2id Hasher: Hash, Verify, Burn (decoy)
    │       └── token/                   # Generator: New, Digest
    └── shared/
        ├── domain/validation/           # validation.Error, Fields
        └── infra/
            ├── httpserver/              # Router, middlewares (RequireJSON 415, throttle 429), problem+json
            └── postgres/migrations/     # 00001_create_users.sql, 00002_create_sessions.sql
```

**Structure Decision**: layer first, then domain (`.agents/architecture/backend.md`). Restructured on
2026-12-11 into the `auth` module (domain / app / infra, repository ports) on top of a shared kernel
(constitution 5.0.0); behaviour unchanged.

## Complexity Tracking

None.
