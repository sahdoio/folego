# Tasks: User authentication (sign-up, sign-in and session)

**Input**: Design documents from `/specs/001-user-auth/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/auth-api.md

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency)
- **[Story]**: user story (US1, US2, US3)

## First implementation (PHP/Bootgly, 2026-12-10) — superseded

- [x] T001–T026 Sign-up, sign-in, sign-out and current session on Bootgly 1.4 (Docker), with service
  tests, lint and the curl walkthrough. Removed in `002-go-next-monorepo`; see git history
  (`85003a4`).

## Go port (spec 002, 2026-12-11)

Same contract. See [plan.md](./plan.md).

- [x] T027 Migrations `0001_create_users.sql` and `0002_create_sessions.sql` + runner in `backend/internal/database`
- [x] T028 [P] Queries `backend/internal/queries/auth/users.go` and `sessions.go`
- [x] T029 [P] Services `password` (argon2id, PHC, decoy) and `token` (random token, SHA-256 digest)
- [x] T030 [US1] Use case `RegisterUser` with validation keys
- [x] T031 [US2] Use cases `LogIn` (uniform timing), `StartSession`, `EndSession`
- [x] T032 [US3] Use case `CurrentUser`
- [x] T033 HTTP handlers, `FOLEGOSID` cookie, `requireJSON`, `throttle`, translated problem+json (`backend/internal/httpapi`)
- [x] T034 Demo account seed in `backend/cmd/api/main.go` (`SEED_DEMO=1`)
- [x] T035 `go test` for every use case and handler (full flow, session rotation, 429, both locales)
- [x] T036 [P] Bruno requests in `bruno/Auth/`
- [x] T037 Quickstart walkthrough run through the web app proxy

## Dependencies

Migrations → queries and services (parallel) → use cases → handlers → tests, Bruno and quickstart.
