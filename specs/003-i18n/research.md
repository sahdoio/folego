# Research: English and Brazilian Portuguese

**Feature**: `003-i18n` · **Date**: 2026-12-11

## R1. Where the API translates

**Decision**: use cases return keys; the HTTP layer translates through `internal/i18n`.

**Rationale**: keeps use cases free of presentation (principle II) and lets clients rely on a stable
`code`.

## R2. Locale negotiation in Go

**Decision**: a ~40-line `Accept-Language` parser in `internal/i18n` (quality values, language-prefix
match: any `pt*` → `pt-BR`).

**Alternatives**: `golang.org/x/text/language` matcher — complete BCP 47 support, but a new module for
two locales. Revisit if a third locale with regional variants appears.

## R3. Catalog format

**Decision**: flat JSON (`{"auth.email_taken": "..."}`) embedded with `embed`; a test asserts both
catalogs hold the same keys.

## R4. Web app i18n

**Decision**: the approach of the Next.js 16 internationalization guide — `app/[lang]` routes,
JSON dictionaries loaded in Server Components, and `proxy.ts` redirecting locale-less paths by
`Accept-Language` — with a small hand-written negotiator.

**Alternatives**: `next-intl`, `@formatjs/intl-localematcher` + `negotiator` — more features
(plurals, formatting) than two static pages need. Revisit when plurals or ICU formatting appear.
