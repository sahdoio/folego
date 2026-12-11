# Testing

- **MUST** — Every use case has tests (`go test`) against real PostgreSQL, wired with the real
  adapters through the module facade: `auth.Deps(postgrestest.New(t))` (swap a port such as the
  clock in `Deps` before `authapp.New` / `auth.FromDeps`). `postgrestest.New(t)` gives each test its own migrated schema in `folego_test`,
  dropped afterwards. Run them with `make test`, which starts the infrastructure and loads
  `TEST_DATABASE_URL` / `TEST_REDIS_URL`.
- **SHOULD** — Use-case tests live in the external test package (`package app_test`), so they use
  only the public API.
- **MUST** — Every migration's Down works: `shared/infra/postgres` migrates up, down to zero and up again.
- **MUST** — `internal/architecture_test.go` stays green: it fails when an import breaks the module
  and layer rules of [architecture.md](architecture.md).
- **SHOULD** — Handler tests use `shared/infra/httpserver/apitest` over
  `httpserver.New(httpserver.Options{}, module)`.
- **MUST** — Every endpoint has an HTTP test through `httptest` covering its status codes, and a
  Bruno request with a test.
- **SHOULD** — Test behaviour through the public API of a package (`Execute`, the HTTP handler), not
  its internals.
- **SHOULD** — Test both locales where a response carries translated text.
- **MUST** — The frontend passes `npm run lint` and `npm run build` (type check). Dictionaries are
  typed so a missing key fails the build.
- Test names and failure messages are in English.
