# Security

- **MUST** — Passwords are hashed with argon2id (`modules/auth/infra/password`, behind the `PasswordHasher` port) and are never stored, returned
  or logged in plain text. Parameters that carry secrets are never logged.
- **MUST** — Credential failures are uniform: one message and the same timing whether or not the
  email exists (verify against a decoy hash).
- **MUST** — Sessions: random token in the `FOLEGOSID` cookie (HttpOnly, SameSite=Lax, Secure under
  HTTPS); the database stores only its SHA-256 digest; a new session id on sign-in and sign-out.
- **MUST** — Write endpoints accept only `application/json` (CSRF defence for a same-origin API with
  no CORS). The browser reaches the API only through the Next.js `/api/*` proxy.
- **MUST** — Sensitive endpoints (sign-in, sign-up) are rate limited. `X-Forwarded-For` is trusted
  only with `TRUST_PROXY=1` — the Next.js proxy does not fill it.
- **MUST** — API errors are `application/problem+json` and never expose internals: unexpected errors
  are logged server-side and answered with a generic 500.
- **MUST** — All SQL uses placeholders (`$1`, `$2`, …); never build SQL by concatenating input.
- **MUST** — Never hard-code credentials other than the documented local demo account and the
  local-container credentials in `.env.example`; `.env` is never committed; configuration
  comes from environment variables.
