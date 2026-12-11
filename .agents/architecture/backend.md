# Backend architecture (`backend/`)

A **modular, pragmatic Clean Architecture** built on ports and adapters:

- the code is split into **modules**, each with its own `domain`, `app` and `infra`;
- business rules are concentrated in **use cases**;
- the domain is **anemic**;
- dependencies are inverted towards every external resource;
- a **shared kernel** holds what every module uses.

Modules are not strict bounded contexts: some coupling between them is accepted. The rules are in
[rules/architecture.md](../rules/architecture.md); this page explains them.

```
                    ┌──────────────── modules/<m> ────────────────┐
 HTTP ─► shared/infra/httpserver ─► infra/httpapi ─► app (use case)  │
                    │                                   │ ports      │
                    │      infra/postgres, others  ◄────┘ adapters   │
                    │      domain: entities, rules, errors, ports    │
                    └────────────────────────────────────────────────┘
              shared/domain (validation) · shared/infra (postgres, i18n, ratelimit)
```

Within a module, dependencies point inwards: `infra` → `app` → `domain`.
`internal/architecture_test.go` fails the build when an import breaks a rule:

- a use case imports infra or a driver;
- shared code imports a module;
- an adapter reaches into another module's app.

```
backend/
├── cmd/                          # processes: read env, build modules, run
│   ├── api/main.go               # httpserver.New(options, auth.New(db), …)
│   ├── migrate/main.go           # goose: up | down | status | reset | fresh | create NAME
│   └── seed/main.go              # idempotent demo data, through use cases
└── internal/
    ├── architecture_test.go      # enforces the dependency rules
    ├── modules/
    │   └── auth/
    │       ├── auth.go           # facade + composition root: Deps, New, FromDeps, Routes
    │       ├── domain/           # User, Session, rules, errors, ports.go
    │       ├── app/              # RegisterUser, LogIn, StartSession, EndSession, CurrentUser
    │       └── infra/
    │           ├── postgres/     # UserRepository, SessionRepository (the module's SQL)
    │           ├── httpapi/      # handlers + Routes, FOLEGOSID cookie
    │           ├── password/     # argon2id → PasswordHasher
    │           └── token/        # session tokens → TokenGenerator
    └── shared/
        ├── domain/validation/    # validation.Error / Fields
        └── infra/
            ├── httpserver/       # Router, Module, middlewares, WriteProblem…; apitest/ for tests
            ├── postgres/         # pool, goose migrations (all modules), postgrestest
            ├── i18n/             # Accept-Language + en / pt-BR catalogs (all modules)
            └── ratelimit/        # Redis / in-memory limiter
```

Package names repeat across modules, so imports use `<module><layer>` aliases: `authdomain`,
`authapp`, `authpg`, `authhttp`. Inside its own `app` and `infra/postgres`, a module imports its
domain plainly as `domain`.

## `domain` — entities, rules, errors, ports

- **Anemic**: plain structs (`User`, `Session`, `NewUser`, `Credentials`). Small pure rules with no
  I/O may live here (`NormalizeEmail`, `ValidEmail`, `SessionTTL`); orchestration does not.
- **Errors** carry translation keys, never text: `ErrEmailTaken = errors.New("auth.email_taken")`.
  Validation failures use `validation.Fields` → `*validation.Error{Fields: map[field][]key}`.
- **Ports** live in `domain/ports.go`: the interfaces the use cases need. That covers repositories
  (`UserRepository`, `SessionRepository`) and every other external resource (`PasswordHasher`,
  `TokenGenerator`, later storage, mail, AI). Ports speak domain types, never `*sql.Rows`, HTTP
  types or driver errors.

## `app` — use cases

- **One use case per file, one exported struct, one public method: `Execute`.** Named verb first.

  ```go
  type RegisterUser struct {
      users  domain.UserRepository   // ports, not concrete types
      hasher domain.PasswordHasher
  }

  func NewRegisterUser(users domain.UserRepository, hasher domain.PasswordHasher) *RegisterUser { ... }

  func (u *RegisterUser) Execute(ctx context.Context, in RegisterUserInput) (*domain.User, error) { ... }
  ```

- `app/<module>.go` holds `Deps` (every port plus the clock) and `New(deps)`, which builds all the
  use cases.
- Validation and business rules live here. A use case knows nothing about HTTP: no `net/http`, no
  cookies, no status codes, no user-facing text.
- **Only use cases reach persistence**, always through repository ports.
- A use case never calls another use case, in its own module or another one. Handlers orchestrate.

## `infra` — the module's adapters

- **Driven adapters** implement ports, and each one asserts it at compile time:
  `var _ domain.UserRepository = (*Users)(nil)`.
  - `infra/postgres`: the module's only SQL. Plain parameterized queries (`$1`) with
    `database/sql` over pgx.
  - Driver failures become domain errors here; for example SQLSTATE `23505` becomes
    `ErrEmailTaken`.
- **Driving adapter**: `infra/httpapi`.
  - `New(useCases)` builds the handlers; `Routes(router)` registers them on the shared router,
    choosing `httpserver.RequireJSON` and `router.Throttle` per route.
  - Handlers read the request, call one or more use cases, and write the response.
  - They map domain errors to status codes with `httpserver.WriteProblem`.

## The facade — `modules/<m>/<m>.go`

The module's public face and composition root:

```go
func Deps(db *sql.DB) (authapp.Deps, error)   // production adapters
func New(db *sql.DB) (*Module, error)          // Deps + FromDeps
func FromDeps(deps authapp.Deps) *Module       // tests swap a port (the clock) here
func (m *Module) Routes(r *httpserver.Router)  // satisfies httpserver.Module
```

`cmd/api` builds each module and hands it to `httpserver.New(options, modules...)`. `cmd/seed`
uses `module.UseCases`.

## Coupling between modules

Allowed, on purpose, where it pays off:

- A use case may depend on another module's **domain**: its entities and ports. The facade wires
  in the other module's adapter. Example: workouts need a `StudentRepository` port from the
  students module.
- A handler may call another module's use cases through that module's facade (`module.UseCases`).
- Not allowed: importing another module's `app` from a use case, or its `infra` from anything but a
  facade or `cmd/*`.

## `shared` — the shared kernel

- `shared/domain/validation`: the validation failure every module returns.
- `shared/infra/httpserver`:
  - `New(options, modules...)` registers health, every module's routes and the 404 fallback, then
    wraps everything in the global middlewares;
  - exports `Router`, `Module`, `WriteJSON`, `WriteProblem`, `WriteError`, `ReadBody` and
    `RequireJSON`;
  - `apitest` is a client for handler tests.
- `shared/infra/postgres`: `Open`, `Migrator`, `Migrate`, `RequireMigrated`, the migrations of
  every module, and `postgrestest`.
- `shared/infra/i18n`, `shared/infra/ratelimit`.
- `shared/` never imports a module. Add to it only what two or more modules need, or what is
  cross-cutting plumbing.

## Adding a module (for example, students)

1. `modules/students/domain/`: entity structs, errors with `students.*` keys, and `ports.go` with
   a `StudentRepository` interface.
2. `modules/students/app/`: one file per use case (`create_student.go`), plus `students.go` with
   `Deps` and `New`.
3. Migration: `make db-migration create_students`, with Up and Down.
4. `modules/students/infra/postgres/`: the repository, with its `var _` port assertion.
5. `modules/students/infra/httpapi/`: handlers and `Routes`; keys in both shared catalogs.
6. `modules/students/students.go`: the facade (`Deps`, `New`, `FromDeps`, `Routes`); add it to
   `httpserver.New` in `cmd/api`.
7. Tests:
   - use cases against real PostgreSQL through `students.Deps(postgrestest.New(t))`;
   - handlers with `apitest` over `httpserver.New(httpserver.Options{}, module)`;
   - a Bruno folder `bruno/students/`.

## Database

- `postgres.Open(ctx, url)` (pgx pool), `Migrator(db)` (goose provider), `Migrate(ctx, db)`,
  `RequireMigrated(ctx, db)`.
- Migrations: goose SQL files in `shared/infra/postgres/migrations/`, one ordered sequence for every
  module. Each has `-- +goose Up` and `-- +goose Down`, is embedded and is recorded in
  `goose_db_version`.
  - Create one with `make db-migration create_workouts`; apply with `make db-migrate`.
  - The API refuses to start while a migration is pending.
- Every migration has a working Down. Never edit a migration that has run outside your machine.
- Seed data lives in `cmd/seed` and goes through use cases; it is idempotent.

## Middlewares (`shared/infra/httpserver/middleware.go`)

Plain `func(http.Handler) http.Handler`, no framework.

- Global, outermost first:
  1. `requestID`: X-Request-ID, echoed and included in every log line;
  2. `logRequests`: method, path, status and duration, never query strings, headers or bodies;
  3. `recoverPanics`: logs the stack and answers a generic 500.
- Per route, chosen by each module:
  - `RequireJSON` on writes;
  - `router.Throttle(scope, limit, window, …)` on sensitive routes; it fails open when Redis is
    down.

## Conventions

- `gofmt`, `go vet` clean. Errors wrapped with context: `fmt.Errorf("postgres: find user: %w", err)`.
- Context first: every port method and use case takes `ctx context.Context`.
- Packages do not read environment variables; only `cmd/*` does.
