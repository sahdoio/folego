# Fôlego

Web app for personal trainers and their students. The trainer prescribes workouts; the student runs
them with media, a timer and editable loads. The history shows what was planned and what was done.

**Status:** early development. Accounts and sessions work end to end: the web app has sign-up, sign-in and
sign-out screens over the auth API. The workout features are next.

## Stack

- **Backend:** Go (`net/http`), PostgreSQL, Redis — `backend/`
- **Frontend:** Next.js (App Router, React, TypeScript) — `frontend/`
- **Languages:** English and Brazilian Portuguese

## Quick start

Requirements: Go 1.26+, Node.js 20.9+ and Docker.

```bash
make go
```

This starts PostgreSQL and Redis in Docker, runs the migrations, seeds a demo account and starts the
API on <http://localhost:8090> and the web app on <http://localhost:3030>.

Demo account: `demo@folego.app` / `folego123`.

Run `make` to list every command. The full guide is in [SETUP.md](SETUP.md).

## Common commands

| Command | What it does |
|---------|--------------|
| `make dev` | Start the API and the web app with hot reload |
| `make test` | Run the backend tests |
| `make lint` | Lint and type-check both apps |
| `make bruno` | Run the API collection in `bruno/` against the running app |
| `make down` | Stop PostgreSQL and Redis |

## Docs

- [SETUP.md](SETUP.md): local environment, migrations, troubleshooting
- [docs/backend-architecture.md](docs/backend-architecture.md): how the backend and its modules fit together, explained for Go newcomers
- [AGENTS.md](AGENTS.md): rules and architecture for contributors and AI agents
- [GitHub Project](https://github.com/users/sahdoio/projects/8): specs, one issue per feature (label `spec`)
- [docs/api/](docs/api/) and [docs/data-model.md](docs/data-model.md): API contracts and database schema
