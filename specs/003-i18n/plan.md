# Implementation Plan: English and Brazilian Portuguese

**Branch**: `002-go-next-monorepo` | **Date**: 2026-12-11 | **Spec**: [spec.md](./spec.md)

## Summary

The API returns translation keys from use cases and translates them in the HTTP layer from embedded
`en` / `pt-BR` catalogs, choosing the locale from `Accept-Language`. The web app moves under
`app/[lang]` with JSON dictionaries and a `proxy.ts` redirect. Code, docs, specs and Bruno move to
English. The backend is reorganized into the layers of constitution v3.0.0 in the same change.

## Technical Context

**Language/Version**: Go 1.26+ · TypeScript / Node.js 20.9+

**Primary Dependencies**: none new (see [research.md](./research.md))

**Testing**: `go test` (catalog parity, negotiation, both locales over HTTP) · frontend lint + build ·
Bruno

## Constitution Check

| Principle (v3.0.0) | How the plan complies | Status |
|--------------------|-----------------------|--------|
| I. Spec first | this spec before the code | ✅ |
| II. Clean Architecture | keys in domain errors and use cases, translation in `shared/infra/httpserver` | ✅ |
| III. Standard library first | no new dependency | ✅ |
| IV. Secure by default | unchanged | ✅ |
| V. Testable | parity and negotiation tests, both locales in HTTP tests and Bruno | ✅ |
| VI. Simplicity | flat JSON catalogs, no i18n library | ✅ |
| VII. English code, translated product | this feature | ✅ |

## Project Structure

```text
backend/internal/shared/infra/i18n/   # moved from internal/i18n on 2026-12-11
├── i18n.go                  # Locale, Negotiate(), Translate()
├── i18n_test.go
└── locales/{en,pt-BR}.json
frontend/
├── proxy.ts
├── dictionaries/{en,pt-BR}.json
├── lib/{i18n,api}.ts
└── app/[lang]/{layout,page,api-status}.tsx
```

## Complexity Tracking

None.
