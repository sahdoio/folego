# Feature Specification: English and Brazilian Portuguese

**Feature Branch**: `002-go-next-monorepo` (same branch as the stack migration)

**Created**: 2026-12-11

**Status**: Implemented

**Input**: User description: "Code and comments 100% in English. There can be a translation system: I want English and Portuguese."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - API messages in the user's language (Priority: P1)

A person using the app in English or in Brazilian Portuguese reads every API message (validation,
wrong credentials, rate limit, not found) in their language.

**Why this priority**: the API is the source of every error message the screens will show.

**Independent Test**: send the same failing request with `Accept-Language: en` and with
`Accept-Language: pt-BR`; the `detail` and field errors come back in each language, with the same
`code`.

**Acceptance Scenarios**:

1. **Given** `Accept-Language: pt-BR` (or `pt`, `pt-PT`), **When** sign-in fails, **Then** the detail
   is "E-mail ou senha inválidos." and `code` is `auth.invalid_credentials`.
2. **Given** `Accept-Language: en`, any other language, or no header, **When** sign-in fails,
   **Then** the detail is "Invalid email or password." and `code` is the same.
3. **Given** any translated response, **Then** it carries `Content-Language` and
   `Vary: Accept-Language`.

---

### User Story 2 - Web app in the user's language (Priority: P1)

A person opening the web app sees it in their browser's language (English or Brazilian Portuguese),
with the language in the address so the page can be shared or switched.

**Independent Test**: open `/` with a Portuguese browser and land on `/pt-BR`; with any other
language land on `/en`; both pages show translated text.

**Acceptance Scenarios**:

1. **Given** a browser preferring Portuguese, **When** it opens `/`, **Then** it is redirected to
   `/pt-BR`.
2. **Given** any other preference, **When** it opens `/`, **Then** it is redirected to `/en`.
3. **Given** `/en` or `/pt-BR`, **Then** every visible string comes from that locale's dictionary and
   `<html lang>` matches.

### Edge Cases

- Weighted `Accept-Language` (`fr;q=0.9, pt-BR;q=0.8`) picks the best supported match (`pt-BR`).
- Malformed `Accept-Language` falls back to English.
- An unsupported locale in the path (`/fr`) is treated as an ordinary path: it is redirected to
  `/en/fr` (or `/pt-BR/fr`) and ends in a 404.
- `/api/*`, `/_next/*` and static files are never redirected.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST support the locales `en` (default) and `pt-BR`.
- **FR-002**: The API MUST choose the locale from `Accept-Language`, honouring quality values.
- **FR-003**: Every API problem response MUST include a stable `code` (translation key) and the
  translated `detail`; validation errors MUST map each field to translated messages.
- **FR-004**: User-facing text MUST live only in translation catalogs, and every catalog MUST hold the
  same keys.
- **FR-005**: The web app MUST serve every page under a locale segment and redirect locale-less paths
  by `Accept-Language`.
- **FR-006**: The web app MUST forward the page locale to the API in `Accept-Language`.
- **FR-007**: Code, comments, logs, tests, docs and the Bruno collection MUST be in English.

## Success Criteria *(mandatory)*

- **SC-001**: 100% of API error responses are available in both locales.
- **SC-002**: No user-facing string is hard-coded outside the catalogs (verifiable by review and by
  the catalog parity tests).
- **SC-003**: Spec 001's walkthrough passes in both locales.

## Assumptions

- English is the default because it is the language of the codebase; the Brazilian audience gets
  Portuguese through the browser's language.
- No language switcher yet: the address (`/en`, `/pt-BR`) is enough until the screens spec.
- Translations are maintained by hand in JSON files; no translation service.
