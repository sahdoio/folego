# Architecture

The backend is a **modular, pragmatic Clean Architecture**: ports and adapters, organized in
**modules**. Each module has its own `domain`, `app` and `infra`. Modules are not strict DDD bounded
contexts, and some coupling between them is accepted. The full guide is
[architecture/backend.md](../architecture/backend.md).

```
backend/internal/
├── modules/<module>/          a business area: auth, later students, exercises, workouts, logs
│   ├── <module>.go            facade + composition root: wires adapters → ports → use cases
│   ├── domain/                entities, pure rules, errors, ports
│   ├── app/                   use cases
│   └── infra/                 adapters: postgres (repositories), httpapi (handlers), others
└── shared/                    shared kernel, used by every module
    ├── domain/                cross-module domain pieces (validation)
    └── infra/                 httpserver, postgres (pool, migrations), i18n, ratelimit
```

## Layers inside a module

- **MUST** — Dependencies point inwards: `infra` → `app` → `domain`.
  - `domain` imports only the standard library, `shared/domain` and module domains.
  - `app` imports only the standard library, `shared/domain` and module domains (its own or
    others'). It never imports `infra`, a driver, a third-party library, or another module's
    use cases.
  - `infra` may import its own module, `shared/` and other modules' `domain`.
- **MUST** — Business rules live in **use cases** (`modules/<m>/app`):
  - one action per file, one exported struct per use case, one public method, `Execute`;
  - named verb first: `RegisterUser`, `LogIn`.
  - A use case never calls another use case. Orchestration belongs to the handler; logic shared
    between use cases moves into the domain.
- **MUST** — **Only use cases reach persistence**, and only through **repository ports** declared in
  `modules/<m>/domain/ports.go` and implemented in `modules/<m>/infra/postgres`. Handlers,
  middlewares and commands never touch a repository or SQL.
- **MUST** — Every other external resource is also a port in the domain with an adapter in infra:
  hashing, tokens, storage, mail, queues, AI providers, clocks when time matters.
- **SHOULD** — Keep the domain **anemic but real**:
  - entities and value types are plain structs;
  - small pure rules with no I/O may live there, for example `NormalizeEmail`;
  - so do errors carrying translation keys.

## Modules

- **MUST** — A module exposes itself through its **facade** (`modules/<m>/<m>.go`), which is also
  its composition root:
  - `Deps(db)` returns the production adapters;
  - `New(db)` / `FromDeps(deps)` build the module;
  - it exposes `UseCases` and `Routes(router)`.
  - `cmd/*` builds modules through their facades and passes them to `httpserver.New`. Nothing else
    builds adapters for use cases.
- **MAY** — Modules can be coupled where it pays off:
  - a use case may depend on **another module's domain**, its entities and ports;
  - another module's adapter is then wired in by the facade;
  - a handler may call another module's use cases through that module's facade.
- **MUST NOT** — Reach into another module's `app` from your use cases, or into its `infra` from
  anywhere but a facade or `cmd/*`.
- **MUST** — `shared/` never imports a module. Put something in `shared/` only when two or more
  modules need it, or when it is cross-cutting HTTP or database plumbing.
- Migrations are one ordered goose sequence in `shared/infra/postgres/migrations/`. Name them after
  their module's tables (`00003_create_students.sql`). Translation keys live in the shared
  catalogs, prefixed by module (`auth.*`, `students.*`).

`backend/internal/architecture_test.go` enforces the import rules; `make test` fails on a violation.

## Where things go

| Need | Place |
|------|-------|
| Entity, value type, domain error, pure rule | `modules/<m>/domain/` |
| Port (repository or other external resource) | `modules/<m>/domain/ports.go` |
| Use case | `modules/<m>/app/<verb_noun>.go` |
| SQL / repository adapter | `modules/<m>/infra/postgres/` |
| HTTP handlers and routes of a module | `modules/<m>/infra/httpapi/` |
| Other adapter of one module (hashing, tokens) | `modules/<m>/infra/<name>/` |
| Wiring adapters into use cases | `modules/<m>/<m>.go` (facade) |
| Failure shared by every module (validation) | `shared/domain/validation` |
| Router, middlewares, problem+json | `shared/infra/httpserver` |
| Pool, migrations, test schemas | `shared/infra/postgres` |
| Translation catalogs, rate limiter | `shared/infra/i18n`, `shared/infra/ratelimit` |

## Import aliases

Package names repeat across modules, so alias them as `<module><layer>`:

- `authdomain` for `modules/auth/domain`;
- `authapp` for `modules/auth/app`;
- `authpg` for `modules/auth/infra/postgres`;
- `authhttp` for `modules/auth/infra/httpapi`.

Inside a module's own `app` and `infra/postgres`, the domain is imported plainly as `domain`.

## Language

- **MUST** — Everything in English: code, comments, logs, tests, docs, specs, agent docs, skills,
  Bruno, commits. See [language.md](language.md).
