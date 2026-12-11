# Backend architecture, explained

This guide explains how the Go backend is organized and **why**, following real code. It is
written for someone who knows web development (Laravel, Node…) but is new to Go. The rules
themselves live in [.agents/rules/architecture.md](../.agents/rules/architecture.md); this page is
the "how does it fit together" companion.

## 1. The big picture

```
backend/
├── cmd/api/main.go            ← the program: reads config, builds modules, starts the server
└── internal/
    ├── modules/
    │   └── auth/              ← one module = one business area (accounts and sessions)
    │       ├── auth.go        ← the module's "front door": builds and exposes everything
    │       ├── domain/        ← WHAT the business is: entities, rules, errors, interfaces
    │       ├── app/           ← WHAT the system does: use cases (RegisterUser, LogIn…)
    │       └── infra/         ← HOW it talks to the world: SQL, HTTP, argon2, tokens
    └── shared/                ← tools every module uses: HTTP server, Postgres, i18n…
```

The idea in one sentence: **business rules (domain + app) don't know about the database or HTTP;
infra plugs those in from the outside.** Arrows of dependency always point inwards:

```
infra ──► app ──► domain
```

`app` never imports `infra`. A test (`internal/architecture_test.go`) fails if anyone tries.

## 2. Go in five minutes (what you need for this codebase)

Go has no classes, no constructors, no `implements` keyword and no dependency-injection container.
Everything below is how Go does those jobs with simpler tools.

### Packages are folders

Every folder is a **package**. Files in the same folder share everything; other folders reach in
with `import`.

```go
import "github.com/sahdoio/folego/backend/internal/modules/auth/app"
// now use app.RegisterUser, app.New, …
```

The folder name `internal/` is special: code outside `backend/` cannot import anything under it.
It's Go's way of saying "private to this project".

### Capital letter = public

There is no `public`/`private`. A name that starts with a **capital letter** is visible to other
packages (`RegisterUser`, `Execute`); lowercase is private to the package (`sessionToken`, `h.signUp`).

### Structs + methods instead of classes

```go
type LogIn struct {               // the "class": just data
    users  domain.UserRepository
    hasher domain.PasswordHasher
}

func (u *LogIn) Execute(ctx context.Context, in LogInInput) (*domain.User, error) {
    // the "method": a function with a receiver (u)
}
```

### `New…` functions instead of constructors

Go has no `constructor` keyword. By **convention**, a function called `New` (or `NewSomething`)
builds a value and returns it ready to use:

```go
func NewLogIn(users domain.UserRepository, hasher domain.PasswordHasher) *LogIn {
    return &LogIn{users: users, hasher: hasher}
}
```

So whenever you see `New`, read "constructor". That's all it is. Each package that builds
something has its own `New`, which is why you see several of them: `app.New`, `auth.New`,
`httpserver.New`, `password.New`. Each builds the main thing of **its own** package.

### Interfaces are satisfied implicitly

An interface lists methods. **Any** type that has those methods satisfies it, with no `implements`
declaration:

```go
// domain/ports.go: what the use cases need
type PasswordHasher interface {
    Hash(password string) (string, error)
    Verify(password, hash string) bool
    Burn(password string)
}

// infra/password/password.go: the argon2id implementation
type Hasher struct{ … }
func (h *Hasher) Hash(password string) (string, error) { … }
func (h *Hasher) Verify(password, encoded string) bool { … }
func (h *Hasher) Burn(password string) { … }
// → *Hasher is a PasswordHasher, automatically.
```

Because nothing declares the link, adapters add a one-line compile-time check:

```go
var _ domain.UserRepository = (*Users)(nil)  // "fail to compile if *Users stops matching"
```

### Errors are values, `ctx` comes first

Functions return `(result, error)`; callers check `if err != nil`. Every operation that may do I/O
takes a `context.Context` first, so a cancelled request stops its database queries too.

### Import aliases

Several packages are called `domain`, `app` or `postgres` (one per module). When a file needs two
of them, it gives each a name:

```go
authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
authpg  "github.com/sahdoio/folego/backend/internal/modules/auth/infra/postgres"
```

## 3. The three layers of a module

### `domain/`: the business vocabulary

Plain structs and small pure rules. No database, no HTTP.

- `user.go`: `User`, `NewUser`, `Credentials`, `NormalizeEmail`, `ValidEmail`
- `session.go`: `Session`, `StoredSession`
- `auth.go`: `SessionTTL`, `ErrEmailTaken`, `ErrInvalidCredentials`. Errors are translation keys,
  never text.
- `ports.go`: the **interfaces** the use cases need from the outside world:
  `UserRepository`, `SessionRepository`, `PasswordHasher`, `TokenGenerator`.

"Port" just means "an interface the core declares, so the outside can plug into it".

### `app/`: the use cases

One file per action, each a struct with one `Execute` method: `RegisterUser`, `LogIn`,
`StartSession`, `EndSession`, `CurrentUser`. This is where the business rules live (validation,
"an unknown email still costs a hash verification", …).

A use case only holds **interfaces** (ports), never concrete types:

```go
type RegisterUser struct {
    users  domain.UserRepository   // not *postgres.Users
    hasher domain.PasswordHasher   // not *password.Hasher
}
```

That's what lets us swap Postgres for a fake in a test, or argon2 for something else, without
touching the rule.

`app/auth.go` adds two helpers:

```go
type Deps struct {                 // every port the module's use cases need
    Users    domain.UserRepository
    Sessions domain.SessionRepository
    Hasher   domain.PasswordHasher
    Tokens   domain.TokenGenerator
    Now      func() time.Time      // the clock, replaceable in tests
}

func New(deps Deps) *UseCases {    // builds all five use cases at once
    return &UseCases{
        RegisterUser: NewRegisterUser(deps.Users, deps.Hasher),
        LogIn:        NewLogIn(deps.Users, deps.Hasher),
        …
    }
}
```

`Deps` is just a bag so we don't pass five arguments around. `UseCases` is just a bag holding the
five use cases, so a handler can call `useCases.LogIn.Execute(…)`.

### `infra/`: the adapters

Concrete code that talks to the world and **implements the ports**:

| Folder | Implements | Uses |
|--------|-----------|------|
| `infra/postgres/` | `UserRepository`, `SessionRepository` | SQL over pgx |
| `infra/password/` | `PasswordHasher` | argon2id |
| `infra/token/` | `TokenGenerator` | crypto/rand + SHA-256 |
| `infra/httpapi/` | (the other direction: it *calls* use cases) | `net/http` |

`httpapi` is the "driving" side: an HTTP request comes in, a handler reads it, calls a use case and
writes the response. The others are "driven": the use case calls them through a port.

## 4. `modules/auth/auth.go`: why it has `New` and what it calls

This is the file that usually confuses people. It's the module's **front door and assembly
line**: the one place that knows both the use cases and the concrete adapters, and connects them.
(This role is often called the *composition root*.)

Something has to say "the `UserRepository` the use cases need is the Postgres one". It can't be
the use case (that would make it depend on Postgres), and it shouldn't be `main.go` (it would
become huge as modules grow). So each module assembles itself:

```go
// 1. Deps: build the real adapters and put them in the bag the use cases expect.
func Deps(db *sql.DB) (authapp.Deps, error) {
    hasher, err := password.New()          // argon2id adapter
    if err != nil {
        return authapp.Deps{}, err
    }
    return authapp.Deps{
        Users:    authpg.NewUsers(db),     // Postgres adapter → UserRepository port
        Sessions: authpg.NewSessions(db),  // Postgres adapter → SessionRepository port
        Hasher:   hasher,                  // argon2 adapter   → PasswordHasher port
        Tokens:   token.Generator{},       // token adapter    → TokenGenerator port
    }, nil
}

// 2. FromDeps: given the plugged-in ports, build the use cases and the HTTP handlers.
func FromDeps(deps authapp.Deps) *Module {
    useCases := authapp.New(deps)
    return &Module{UseCases: useCases, handlers: authhttp.New(useCases)}
}

// 3. New: the normal path, 1 + 2 with the production adapters.
func New(db *sql.DB) (*Module, error) {
    deps, err := Deps(db)
    if err != nil {
        return nil, err
    }
    return FromDeps(deps), nil
}

// 4. Routes: lets the HTTP server ask the module to register its endpoints.
func (m *Module) Routes(router *httpserver.Router) {
    m.handlers.Routes(router)
}
```

Why split `New` into `Deps` and `FromDeps`? **Tests.** A test can take the real adapters, swap
one, and build the module:

```go
deps, _ := auth.Deps(postgrestest.New(t))          // real adapters over a throw-away schema
deps.Now = func() time.Time { return frozenClock }  // …but a fake clock
useCases := authapp.New(deps)
```

That's how `TestCurrentUserExpiredSession` jumps 30 days into the future without waiting.

## 5. Following a request: `POST /api/session` (log in)

**At start-up** (`cmd/api/main.go`), once (simplified; the real code checks every error):

```go
db, _ := postgres.Open(ctx, databaseURL)            // shared: connection pool
authModule, _ := auth.New(db)                        // module assembles itself (section 4)
handler := httpserver.New(options, authModule)       // shared server asks each module for routes
http.Server{Addr: ":8090", Handler: handler}.ListenAndServe()
```

`httpserver.New` calls `authModule.Routes(router)`, which registers:

```go
r.Handle("POST /api/session", httpserver.RequireJSON(r.Throttle("login", 5, time.Minute, http.HandlerFunc(h.logIn))))
```

Read it inside-out: `h.logIn` is the handler; `Throttle` wraps it with a rate limit (5 per
minute); `RequireJSON` wraps that with a Content-Type check. Wrapping functions like this is how
Go does middleware.

**On each request:**

```
Bruno ─► Next.js :3030 /api/session ─► Go :8090
  shared/infra/httpserver   requestID → logRequests → recoverPanics   (global middlewares)
                            RequireJSON → Throttle                    (route middlewares)
  auth/infra/httpapi        h.logIn: read JSON body, call the use case
  auth/app                  LogIn.Execute: validate, look up credentials, verify password
  auth/domain (ports)       users.FindCredentials(…), hasher.Verify(…)
  auth/infra/postgres       SELECT id, password FROM users WHERE email = $1
  auth/infra/password       argon2id comparison
  back in h.logIn           StartSession.Execute → set FOLEGOSID cookie → 200 JSON
                            or ErrInvalidCredentials → 401 problem+json, translated
```

Notice that `LogIn.Execute` never sees an HTTP request or SQL; it only sees ports. And the handler
never sees SQL; it only sees use cases.

## 6. `shared/`: the toolbox

Things every module needs, which never import a module:

- `shared/domain/validation`: `validation.Fields` / `validation.Error`, the "field X is invalid"
  failure every use case returns.
- `shared/infra/httpserver`: the router, global middlewares, `WriteProblem`, `ReadBody`, and the
  `Module` interface (`Routes(router)`) that every module's facade satisfies.
- `shared/infra/postgres`: connection pool, **all** migrations (one ordered sequence), and
  `postgrestest` (a fresh schema per test).
- `shared/infra/i18n`: `en` / `pt-BR` catalogs for every module's keys.
- `shared/infra/ratelimit`: Redis / in-memory counters.

## 7. How modules relate

Modules may lean on each other a little, on purpose:

- **OK:** a use case in `workouts` using `students`' domain (its `Student` struct or its
  `StudentRepository` port); the `workouts` facade then plugs in the `students` Postgres adapter.
- **OK:** a handler calling another module's use cases through that module's facade.
- **Not OK:** a use case importing another module's `app` or `infra`; `shared/` importing any
  module.

## 8. Adding a module

1. `domain/`: write the structs and the ports.
2. `app/`: write the use cases.
3. Migration: `make db-migration create_x`.
4. `infra/`: write the adapters.
5. Facade: `Deps`, `New`, `FromDeps`, `Routes`.
6. Register it in `cmd/api`: `httpserver.New(options, authModule, studentsModule)`.

The step-by-step checklist is the `folego-feature` skill
([.agents/skills/folego-feature/SKILL.md](../.agents/skills/folego-feature/SKILL.md)).

## Glossary

| Term | Meaning here |
|------|--------------|
| Module | A business area with its own domain, app and infra (`auth`, later `students`…) |
| Use case | One business action, a struct with `Execute` (`LogIn`) |
| Port | An interface the domain declares for something external (`UserRepository`) |
| Adapter | Concrete code implementing a port, or calling use cases (`postgres.Users`, `httpapi`) |
| Facade / composition root | `modules/<m>/<m>.go`: wires adapters into ports and exposes the module |
| `New` | Go's constructor convention: builds and returns a ready value |
| Anemic domain | Entities are plain data; behaviour lives in use cases |
