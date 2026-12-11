# Research: User authentication

**Feature**: `001-user-auth` · **Date**: 2026-12-10, revised 2026-12-11 (Go port)

> The first version used the Bootgly framework's components. The decisions below are those of the Go
> version; the contract did not change.

## R1. Password hashing

**Decision**: argon2id from `golang.org/x/crypto/argon2` with m=64 MiB, t=4, p=1, stored in PHC format
(`$argon2id$v=19$m=65536,t=4,p=1$...`) and compared with `crypto/subtle.ConstantTimeCompare`, behind
`services/password`.

**Rationale**: the standard library has no argon2; `x/crypto` is maintained by the Go team. Same
policy as the Bootgly version and the current OWASP recommendation (FR-005). Parameters are read from
the hash itself, so the policy can change without invalidating old hashes.

**Alternatives**: `bcrypt` (also in `x/crypto`) — weaker against GPUs; `alexedwards/argon2id` — a thin
wrapper over the same `x/crypto`, one more dependency.

## R2. Uniform sign-in timing

**Decision**: an unknown email verifies the password against a decoy hash (computed once at
start-up), so both failures cost one argon2id verification (FR-007, SC-002).

## R3. Database and duplicates

**Decision**: SQLite through `modernc.org/sqlite` (pure Go, no cgo). The unique index on
`users.email` is the only duplicate gate: `SQLITE_CONSTRAINT_UNIQUE` becomes `ErrDuplicate` in the
queries layer and `ErrEmailTaken` in the use case (FR-004, no read-then-write race).

## R4. Session

**Decision**: a random 32-byte token in the `FOLEGOSID` cookie (HttpOnly, SameSite=Lax, Path=/,
Secure under HTTPS, 30 days). The `sessions` table stores the token's SHA-256. Sign-up and sign-in
delete the device's previous session and create a new one (new id, FR-008); sign-out deletes the
session and expires the cookie. Expired sessions are swept whenever a session is created.

**Alternatives**: stateless signed cookie (no real sign-out); JWT (out of scope, no native app);
`gorilla/sessions` (a dependency for what fits in ~60 lines).

## R5. CSRF protection

**Decision**: the `requireJSON` middleware on write routes: only `Content-Type: application/json`,
otherwise 415. `SameSite=Lax` cookie. The API allows no CORS; the web app reaches it through the
Next.js proxy, on the same origin.

## R6. Rate limit

**Decision**: in-memory fixed window per IP: sign-in 5/60 s, sign-up 5/600 s (FR-011), with
`Retry-After`. The IP is the peer's; `X-Forwarded-For` is read only with `TRUST_PROXY=1` (see spec 002,
research R7: the Next.js proxy does not fill that header).

## R7. Error format

**Decision**: `application/problem+json` (`type`, `title`, `status`, `code`, `detail`, `errors` on
validation). Use cases return domain errors carrying translation keys (`*ValidationError`,
`ErrEmailTaken`, `ErrInvalidCredentials`) and the HTTP layer translates them (spec 003).
