# Architecture overview

```
browser ──► Next.js (frontend/, :3030) ──/api/* rewrite──► Go API (backend/, :8090) ──► PostgreSQL
                                                                         └──────► Redis
```

- The browser only talks to the web app's origin. `next.config.ts` rewrites `/api/*` to `API_URL`,
  so the session cookie is first-party and the API needs no CORS.
- The API is a REST JSON service; errors are `application/problem+json` with a stable `code`.
- The API is a modular, pragmatic Clean Architecture (ports and adapters):
  - each module in `modules/<m>/` has a `domain` (entities, ports), an `app` (use cases) and an
    `infra` (adapters);
  - a shared kernel lives in `shared/`;
  - dependencies point inwards;
  - see [backend.md](backend.md) and [rules/architecture.md](../rules/architecture.md).
- Both apps are translated into `en` and `pt-BR` ([i18n.md](i18n.md)).
- PostgreSQL holds the data; Redis holds shared, short-lived state (rate-limit counters, later
  cache and queues), so the API can run as several processes.
- Development is hybrid: PostgreSQL and Redis run in Docker Compose; the API and the web app run on
  the host with hot reload ([SETUP.md](../../SETUP.md)). Object storage for media joins the compose
  file with the media feature.
