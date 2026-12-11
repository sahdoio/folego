# Quickstart: Go + Next.js monorepo

Requirements: Go 1.26+, Node.js 20.9+ and Docker (PostgreSQL and Redis since spec 004).

```bash
make go        # infra, dependencies, migrations, seed
make dev       # API on :8090 and web app on http://localhost:3030
make test      # go test
make lint      # go vet + gofmt, frontend lint + build
```

## Walkthrough

```bash
curl -s localhost:3030/api/health          # {"status":"ok"} through the proxy
curl -s localhost:3030/api/nothing         # 404 problem+json
open http://localhost:3030                 # redirects to /en or /pt-BR; shows "API: online"
```

Then run `specs/001-user-auth/quickstart.md` (base `http://localhost:3030/api`) and
`make bruno`.
