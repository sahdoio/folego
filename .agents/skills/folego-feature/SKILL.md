---
name: folego-feature
description: Add or change a backend module or feature in Fôlego following its modular Clean Architecture (modules/<module>/{domain,app,infra}, shared kernel, use cases, repository ports and adapters, module facade). Use when implementing a spec's backend tasks, creating a module, adding a use case, entity, repository, migration, endpoint or external adapter, or when unsure where backend code belongs.
---

# Building a backend module or feature in Fôlego

Read first:

- `.agents/rules/architecture.md` (the rules);
- `.agents/architecture/backend.md` (the guide).

Everything you write is in English, including this kind of file. User-facing text goes through
translation keys in both catalogs.

## 0. Spec first, and pick the module

- The behaviour change must exist as a spec issue (label `spec`) with its plan and tasks. If it
  does not, stop and write it first (skill `folego-spec`).
- Pick the module, which is a business area: `auth`, `students`, `exercises`, `workouts`, `logs`.
  - Add to an existing module when the feature belongs to its area.
  - Create a new module when it is a new area.
  - Never put business code in `shared/`.

## 1. Domain — `backend/internal/modules/<m>/domain/` (package `domain`)

- Entities and value types as plain structs (anemic). Pure rules with no I/O may be functions here.
- Errors carry translation keys prefixed by the module:
  `ErrStudentNotFound = errors.New("students.not_found")`.
- `ports.go`: one interface per external need of the use cases.
  - Repositories first (`StudentRepository`), then any other resource (storage, mail, clock…).
  - Ports speak domain types and take `ctx context.Context` first.
  - "Not found" is `nil, nil` or a domain error, never `sql.ErrNoRows`.
- Imports: the standard library, `shared/domain/...` and module domains only. Using another
  module's domain is allowed coupling, for example a `StudentRepository` used by workouts.

## 2. Use cases — `backend/internal/modules/<m>/app/` (package `app`)

- One file per use case, verb first (`create_student.go` → `CreateStudent`), one `Execute` method.
- Fields are ports; the constructor takes ports.
- Validate with `validation.Fields{}`: `fields.Add("name", "students.name_required")`, then
  `fields.Err()`.
- `<m>.go` in `app/`: a `Deps` struct (every port plus `Now func() time.Time`) and
  `New(deps) *UseCases`.
- Never import `infra`, SQL, drivers, `net/http` or another module's `app`. Never call another use
  case, and never write user-facing text.

## 3. Migration — `backend/internal/shared/infra/postgres/migrations/`

```bash
make db-migration create_students
```

Fill both `-- +goose Up` and `-- +goose Down`. All modules share one ordered sequence. Never edit a
migration that ran outside your machine.

## 4. Adapters — `backend/internal/modules/<m>/infra/`

- `postgres/` (package `postgres`, imported elsewhere as `<m>pg`): the repositories.
  - Assert the port: `var _ domain.StudentRepository = (*Students)(nil)`.
  - Use `$1` placeholders only, and wrap errors as `fmt.Errorf("postgres: …: %w", err)`.
  - Turn constraint violations into domain errors (SQLSTATE `23505` → `ErrXTaken`).
- `httpapi/` (imported as `<m>http`): `New(useCases)` and `Routes(r *httpserver.Router)`.
  - Use `httpserver.RequireJSON` on writes and `r.Throttle(...)` on sensitive routes.
  - Handlers map domain errors to statuses with `httpserver.WriteProblem` (`*validation.Error`
    → 422, …).
  - Add new keys to **both** `shared/infra/i18n/locales/en.json` and `pt-BR.json`.
- Other resources: `infra/<name>/` implementing the domain port.

## 5. Facade — `backend/internal/modules/<m>/<m>.go`

- `Deps(db)` returns the production adapters, `New(db)`, `FromDeps(deps) *Module`,
  `Routes(router)`, and `var _ httpserver.Module = (*Module)(nil)`.
- Register the module in `cmd/api/main.go`: `httpserver.New(options, authModule, studentsModule)`.
  Use `module.UseCases` in `cmd/seed` if it needs demo data.
- If a use case needs another module's port, the facade wires that module's adapter. Nothing else
  builds adapters.

## 6. Tests and checks

- Use cases: `package app_test`, against real PostgreSQL via `<m>.Deps(postgrestest.New(t))`. Swap
  the clock in `Deps` when time matters.
- Handlers: `package httpapi_test` with `apitest.New(t, httpserver.New(httpserver.Options{}, module))`.
  Cover every status code, and both locales where text is returned.
- Bruno: a request per endpoint in `bruno/<m>/`, with docs and a test.
- Run:
  - `make test` (includes `architecture_test.go`);
  - `make lint`;
  - `make bruno` against `make dev`;
  - the spec issue's Quickstart, `docs/api/` and `docs/data-model.md`.
- Update the spec's contracts, data-model and quickstart, and `.agents/` if a rule changed.

## Smells — stop and fix

- A handler, middleware or command calling a repository or running SQL.
- `app/` importing `infra/`, `database/sql`, pgx, Redis or `net/http`.
- A use case holding a concrete adapter instead of a port.
- A use case calling another use case, in any module.
- One module importing another's `app` or `infra`, outside a facade or `cmd/*`.
- `shared/` importing a module.
- Business code in `shared/`.
- Business rules in a handler or in SQL.
- Portuguese anywhere outside `pt-BR.json`.
