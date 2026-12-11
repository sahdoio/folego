# Feature Specification: Go + Next.js monorepo

**Feature Branch**: `002-go-next-monorepo`

**Created**: 2026-12-11

**Status**: Implemented

**Input**: User description: "The project changed stack: go ahead with Go on the backend and Next.js on the frontend. Update everything that is needed."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run both apps locally (Priority: P1)

A Fôlego developer clones the repository and starts the API and the web app with Go and Node.js
installed, without Docker. The web app serves the browser and forwards `/api/*` calls to the API, on
the same origin.

**Why this priority**: it is the base of every following feature (screens, roles, workouts).

**Independent Test**: start both apps, open the web app's home page and see the API status;
`GET /api/health` through the web app's port answers `{"status":"ok"}`.

**Acceptance Scenarios**:

1. **Given** both apps running, **When** the browser asks the web app for `/api/health`, **Then** it
   gets the API's response, with no CORS.
2. **Given** the API is down, **When** the home page opens, **Then** it shows the API as unavailable
   without breaking.
3. **Given** an unknown API path, **When** it is requested, **Then** the response is a 404
   `application/problem+json`.

---

### User Story 2 - Spec 001 authentication on the new API (Priority: P1)

The whole spec 001 contract (sign-up, sign-in, sign-out, current session) still holds on the new API,
with the same statuses, messages and security rules.

**Why this priority**: 001 is the only delivered feature; the stack change must not lose it.

**Independent Test**: spec 001's `curl` walkthrough, pointed at the web app, passes in full.

**Acceptance Scenarios**:

1. **Given** the new API, **When** the 001 walkthrough runs, **Then** every status and message matches
   `specs/001-user-auth/contracts/auth-api.md`.
2. **Given** the session cookie issued by the API, **When** it goes through the web app proxy,
   **Then** the browser receives it and sends it back normally.

### Edge Cases

- Rate limit behind the proxy: an `X-Forwarded-For` sent by the client never changes the origin the
  API considers; the API reads that header only when configured to trust a reverse proxy.
- Missing database on first run: the API creates the file and applies the migrations at start-up.
- Migrations already applied do not run again.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The repository MUST hold two independent apps: `backend/` (API) and `frontend/` (web
  app).
- **FR-002**: The web app MUST forward `/api/*` to the API, preserving method, body, headers and
  cookies.
- **FR-003**: The API MUST expose `GET /api/health` answering `{"status":"ok"}`.
- **FR-004**: The API MUST answer any unknown route with a 404 problem+json.
- **FR-005**: The API MUST apply pending migrations at start-up and create the demo account in
  development.
- **FR-006**: The API MUST honour the spec 001 contract with no behaviour change.
- **FR-007**: Each app MUST have a test command and a check command (lint/vet/types).
- **FR-008**: The Bootgly code and instructions MUST be removed from the repository.

## Success Criteria *(mandatory)*

- **SC-001**: From clone to running app in at most 3 documented commands.
- **SC-002**: Spec 001's walkthrough passes 100% through the web app.
- **SC-003**: Tests and checks of both apps pass.

## Assumptions

- Local development with Go and Node.js installed (no Docker).
- SQLite for the MVP; PostgreSQL before production (pending decision in Notion).
- At this stage the web app has only the home page with the API status; the sign-in and sign-up
  screens are the next spec.
