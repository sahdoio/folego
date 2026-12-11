# API contract: Authentication

Base: `http://localhost:3000/api` (the web app; Next.js proxies to the Go API on `:8090`) · Body: JSON ·
Session: `FOLEGOSID` cookie (HttpOnly, SameSite=Lax).
Errors: `application/problem+json` with a stable `code` and a translated `detail`
(see `specs/003-i18n/contracts/problem.md`; send `Accept-Language: pt-BR` for Portuguese).
Writes (`POST`/`DELETE`) require `Content-Type: application/json`, otherwise **415**.

## `User` object

```json
{ "id": 1, "name": "Ana", "email": "ana@email.com", "created_at": "2026-12-10T17:00:00Z" }
```

## `POST /api/users` — create an account (US1)

Request:
```json
{ "name": "Ana", "email": "Ana@Email.com", "password": "secret123", "password_confirmation": "secret123" }
```

| Status | When | Body |
|--------|------|------|
| 201 | Account created; session started (`Set-Cookie`) | `{ "user": User }` |
| 409 | Email already registered | problem, `code: "auth.email_taken"` |
| 415 | Body is not JSON | problem, `code: "http.unsupported_media_type"` |
| 422 | Validation | problem, `code: "validation.failed"`, `errors: { "field": ["message"] }` |
| 429 | More than 5 sign-ups in 10 min from the same origin | problem, `code: "http.too_many_requests"` |

## `POST /api/session` — sign in (US2)

Request: `{ "email": "ana@email.com", "password": "secret123" }`

| Status | When | Body |
|--------|------|------|
| 200 | Valid credentials; new session (`Set-Cookie`) | `{ "user": User }` |
| 401 | Unknown email **or** wrong password | problem, `code: "auth.invalid_credentials"` |
| 415 / 422 / 429 | As above (429: more than 5 attempts per minute) | problem |

## `DELETE /api/session` — sign out (US2)

No body required (`Content-Type: application/json` still required). Always **204**, even without a
session.

## `GET /api/session` — who is signed in (US3)

| Status | When | Body |
|--------|------|------|
| 200 | There is a session and the account exists | `{ "user": User }` |
| 401 | No session (or the account is gone) | problem, `code: "auth.unauthenticated"` |
