# Research: Go + Next.js monorepo

**Feature**: `002-go-next-monorepo` · **Date**: 2026-12-11

## R1. Why leave Bootgly

**Decision**: backend in Go (standard library `net/http`) and frontend in Next.js (App Router, React,
TypeScript), in `backend/` and `frontend/`.

**Rationale**: the product needs a rich mobile-first web app (workout execution with a timer, a
calendar), which calls for a React frontend; and a backend that is simple to run — a single binary,
a mature ecosystem, and Google ADK Go support for the future AI spec. The Bootgly server needs Linux
(Docker on macOS), which also goes away.

## R2. HTTP routing

**Decision**: `http.ServeMux` with method patterns (`"POST /api/users"`), available since Go 1.22.

**Alternatives**: chi, gin, echo — the same with more dependencies; unnecessary for this API.

## R3. SQLite driver

**Decision**: `modernc.org/sqlite` through `database/sql`.

**Rationale**: the standard library ships no driver. modernc is pure Go (no cgo), so it builds and
tests without a C toolchain, and it is the most used cgo-free driver. `mattn/go-sqlite3` needs cgo.

## R4. Migrations

**Decision**: numbered `.sql` files in `backend/internal/database/migrations/`, embedded with `embed`
and applied at start-up by a ~40-line runner with a `schema_migrations` table.

**Alternatives**: goose, golang-migrate — useful with several databases and rollbacks; YAGNI now.
Revisit when moving to PostgreSQL.

## R5. Password hashing

**Decision**: argon2id from `golang.org/x/crypto/argon2` (m=64 MiB, t=4, p=1), in PHC format
(`$argon2id$v=19$m=65536,t=4,p=1$<salt>$<hash>`), the same format Bootgly produced.

**Rationale**: the standard library has no argon2; `x/crypto` is maintained by the Go team. Constant
time comparison with `crypto/subtle`. For an unknown email, verification runs against a decoy hash,
keeping the timing uniform (spec 001, FR-007).

## R6. Session

**Decision**: a `sessions` table (SHA-256 of the token, `user_id`, `expires_at`). A random 32-byte
token in the `FOLEGOSID` cookie (HttpOnly, SameSite=Lax, Path=/, Secure under HTTPS, 30 days). Sign-in
and sign-up delete the device's previous session and create another (new id); sign-out deletes the
session and expires the cookie.

**Rationale**: the database keeps only the digest, so a database leak hands out no valid sessions;
sessions also survive API restarts.

## R7. Rate limit

**Decision**: in-memory fixed window per key (`login:<ip>`, `register:<ip>`), with `Retry-After`.
The IP is `RemoteAddr`. Only with `TRUST_PROXY=1` and a loopback/private peer does the API use the
last value of `X-Forwarded-For`.

**Finding from verification**: the Next.js `rewrites` proxy does **not** append to
`X-Forwarded-For`; it relays the header the client sent. Trusting it by default would let any client
switch "IP" on every attempt. Consequence: behind Next.js alone, every client counts as one IP (the
web app's). Before production, a reverse proxy that fills the header (nginx
`proxy_add_x_forwarded_for`, a cloud load balancer) goes in front and the API runs with
`TRUST_PROXY=1`.

## R8. Frontend proxy

**Decision**: `next.config.ts` `rewrites`: `/api/:path*` → `${API_URL}/api/:path*` (`API_URL`
defaults to `http://localhost:8090`).

**Rationale**: same origin for the browser (spec 001's session cookie and CSRF defence keep working,
no CORS). The proxy does not add `X-Forwarded-For` (see R7).

## R9. Ports

**Decision**: API on `:8090`, web app on `:3000`. `:8080` is commonly taken by other local stacks.

## R10. Checks

**Decision**: backend `go test ./...`, `go vet ./...` and `gofmt -l`; frontend `npm run lint` (ESLint)
and `npm run build` (includes type checking). `./folego.sh` groups the commands.

## R11. API collection

**Decision**: a [Bruno](https://www.usebruno.com) collection in `bruno/` (plain-text `.bru` files,
versioned with the code), run by `./folego.sh bruno` through `npx @usebruno/cli@4.4.0`.

**Rationale**: requests and their tests live in git next to the specs; no account or cloud workspace.
The CLI is pinned and fetched on demand, so it adds nothing to either app's dependencies.
