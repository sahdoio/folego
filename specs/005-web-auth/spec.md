# Feature Specification: Web auth screens

**Feature Branch**: `005-web-auth`

**Created**: 2026-12-11

**Status**: Implemented

**Input**: User description: "Create the first screens connected to the authentication we already
have."

The API side exists (spec 001: `POST /api/users`, `GET|POST|DELETE /api/session`). This feature
adds the web screens that use it. No API change.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create an account (Priority: P1)

A visitor opens the app, chooses "Create account", fills in name, email, password and
confirmation, and lands on the home page already signed in.

**Independent Test**: open `/en/sign-up`, submit valid data, land on `/en` showing "Hello, <name>".

**Acceptance Scenarios**:

1. **Given** valid data, **When** the form is submitted, **Then** the account is created, the
   session cookie is set, and the home page greets the user by name.
2. **Given** invalid fields, **Then** each field shows the API's translated message under it,
   and the values typed so far are kept (except passwords).
3. **Given** an email already registered, **Then** the form shows "This email is already
   registered." (or its pt-BR translation).

---

### User Story 2 - Sign in and sign out (Priority: P1)

A person with an account signs in with email and password, sees the home page signed in, and can
sign out from there.

**Independent Test**: sign in as `demo@folego.app` / `folego123` at `/en/sign-in`, see the
greeting, press "Sign out", and see the signed-out home again.

**Acceptance Scenarios**:

1. **Given** valid credentials, **When** submitted, **Then** the home page greets the user.
2. **Given** wrong credentials, **Then** the form shows "Invalid email or password." without
   saying which one was wrong.
3. **Given** too many attempts, **Then** the form shows the rate-limit message.
4. **Given** a signed-in user on the home page, **When** they press "Sign out", **Then** the
   session ends and the home page shows the signed-out state.

---

### User Story 3 - Home shows who is signed in (Priority: P2)

The home page shows the signed-in user (name and email) with a sign-out button, or, for a
visitor, the product tagline with links to sign in and to create an account. Reloading keeps the
state, since it comes from the session cookie.

**Independent Test**: with a session, reload `/en`: still signed in. Without one: the two links
show.

### Edge Cases

- The API is down: the forms show a generic "Something went wrong. Try again." message; the home
  page shows the signed-out state.
- A signed-in user opening `/sign-in` or `/sign-up` is sent to the home page.
- Every screen exists in `en` and `pt-BR`; API messages come back in the page's language.
- Double submit: the button is disabled while a request is in flight.

## Requirements *(mandatory)*

- **FR-001**: Screens `/[lang]/sign-up` and `/[lang]/sign-in`, linked from the home page and from
  each other.
- **FR-002**: The forms post to the API through the same-origin `/api/*` proxy, so the API's
  `FOLEGOSID` cookie is set directly in the browser.
- **FR-003**: Field errors (`errors`) appear next to their field; other failures (`detail`) appear
  above the submit button. Messages are the API's translated text, never re-translated.
- **FR-004**: The home page reads the current user on the server, forwarding the session cookie
  to `GET /api/session`, inside a `<Suspense>` boundary (Cache Components).
- **FR-005**: Sign-out calls `DELETE /api/session` and refreshes the home page.
- **FR-006**: Every string comes from the `en` / `pt-BR` dictionaries.
- **FR-007**: Mobile-first layout with CSS Modules; labels tied to inputs, errors announced to
  assistive technology (`aria-invalid`, `aria-describedby`, `role="alert"`).

## Success Criteria *(mandatory)*

- **SC-001**: A new visitor can create an account and see themselves signed in in under one
  minute.
- **SC-002**: The quickstart walkthrough passes in both locales.
- **SC-003**: `npm run lint` and `npm run build` pass.

## Out of scope

- Password reset, email verification, "remember me", social sign-in.
- Trainer / student roles and invitations (a later spec).
- Protecting future app pages (each will reuse the session read added here).
