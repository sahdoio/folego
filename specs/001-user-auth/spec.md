# Feature Specification: User authentication (sign-up, sign-in and session)

**Feature Branch**: `001-user-auth`

**Created**: 2026-12-10

**Status**: Implemented (ported to Go in `002-go-next-monorepo`; messages translated by `003-i18n`)

**Input**: User description: "Start with simple user authentication: a users table, sign-up, sign-in and sign-out. Layered architecture, with controllers calling a service layer."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create an account (Priority: P1)

Someone who does not use the app yet enters a name, an email and a password and creates their
account. When done, they are already signed in, with no need to sign in again.

**Why this priority**: without an account no other flow of the product (trainer, student, workouts)
exists. It is the front door.

**Independent Test**: sign up a new account and confirm the response carries the account data and
that, in the same session, the "who am I" query returns that account.

**Acceptance Scenarios**:

1. **Given** an email not yet registered, **When** the person sends a valid name, email and
   password, **Then** the account is created, the person is signed in and receives the account's
   public data (id, name, email, creation date), never the password.
2. **Given** an email that already has an account, **When** someone signs up with it, **Then** the
   sign-up is refused with "This email is already registered." and nothing changes.
3. **Given** invalid data (empty name, malformed email, short password or a different confirmation),
   **When** the person submits the sign-up, **Then** it is refused and each faulty field gets its own
   message.

---

### User Story 2 - Sign in and out (Priority: P1)

Whoever has an account signs in with email and password and, whenever they want, signs out. Signing
out ends the session on that device.

**Why this priority**: together with sign-up it forms the minimum authentication flow; without it an
account only works on the day it was created.

**Independent Test**: with an existing account (registered or demo), sign in, check "who am I", sign
out and check that "who am I" now answers "not authenticated".

**Acceptance Scenarios**:

1. **Given** an existing account, **When** the person sends the right email and password, **Then**
   they are signed in and receive the account's public data.
2. **Given** a wrong password **or** an unknown email, **When** the person tries to sign in,
   **Then** they always get the same message, "Invalid email or password.", with no hint of which one
   is wrong.
3. **Given** a signed-in person, **When** they sign out, **Then** the session ends and their next
   requests are treated as unauthenticated.
4. **Given** many sign-in attempts in a row from the same origin, **When** the limit is exceeded,
   **Then** new attempts are refused for a while with a message to try again later.

---

### User Story 3 - Know who is signed in (Priority: P2)

The app (and later the trainer and student screens) needs to ask "who is signed in right now?" to
decide what to show.

**Why this priority**: it is what the next features will consume; it delivers no value to the end
user by itself, hence P2.

**Independent Test**: without a session the query answers "not authenticated"; after signing in it
answers with the account's public data.

**Acceptance Scenarios**:

1. **Given** a signed-in person, **When** the app queries the current session, **Then** it receives
   the account's id, name, email and creation date.
2. **Given** nobody signed in, **When** the app queries the current session, **Then** it receives
   "not authenticated".

---

### Edge Cases

- An email with uppercase letters or surrounding spaces is the same email
  (`Ana@Email.com ` = `ana@email.com`), on sign-up and sign-in alike.
- Two simultaneous sign-ups with the same email: only one account is created; the other gets "This
  email is already registered.".
- Signing in while signed in with another account: the previous session is replaced by the new one.
- Signing out without a session: succeeds (idempotent), no error.
- Write requests that are not JSON are refused (protection against another site's form posts).
- Account removed from the database while its session still exists: the session query answers "not
  authenticated".

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST allow creating an account with a name (1 to 120 characters), a valid
  email and a password.
- **FR-002**: The system MUST require a password of at least 8 characters and an identical
  confirmation.
- **FR-003**: The system MUST normalize the email (trim surrounding spaces and lowercase it) before
  storing or comparing it.
- **FR-004**: The system MUST prevent two accounts with the same email, including under concurrent
  requests.
- **FR-005**: The system MUST store the password only as a strong hash and never return or log it.
- **FR-006**: The system MUST sign the person in right after sign-up.
- **FR-007**: The system MUST allow signing in with email and password and answer every credential
  failure with one message, with equivalent response time for existing and unknown emails.
- **FR-008**: The system MUST issue a new session identifier on sign-in and on sign-out.
- **FR-009**: The system MUST allow signing out, ending the device's session.
- **FR-010**: The system MUST report the signed-in account (id, name, email, creation date) or "not
  authenticated".
- **FR-011**: The system MUST limit sign-in attempts to 5 per minute and sign-ups to 5 every
  10 minutes, per origin.
- **FR-012**: Error responses MUST follow one structured format, with translated messages (spec 003)
  and, for validation errors, the list of errors per field.
- **FR-013**: A session MUST last up to 30 days without signing in again.

### Key Entities

- **User**: a person with an account. Attributes: identifier, name, email (unique, normalized),
  password (hash only), email verification date (empty in this feature), creation date. Roles
  (trainer/student) come in a later spec.
- **Session**: the link between a device and a signed-in user; created on sign-up/sign-in, destroyed
  on sign-out or expiry.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A person creates an account and is signed in in a single step, in under 1 minute.
- **SC-002**: 100% of wrong-credential attempts get the same message, with no perceptible timing
  difference between existing and unknown emails.
- **SC-003**: No plain-text password appears in the database, in responses or in logs (verifiable by
  inspection).
- **SC-004**: Sign-up, sign-in, sign-out and the session query each answer in under 1 second
  locally.
- **SC-005**: Every acceptance scenario above passes the feature's walkthrough.

## Assumptions

- This feature delivers only the API; screens come in a later spec.
- No email verification, "remember me", password recovery, password change or social login yet.
- No roles (trainer/student) yet; every account is just a "user".
- The web app is served from the same origin as the API, so cookie sessions fit; third-party or
  native apps (tokens) are out of scope.
- A demo account is created automatically in development to ease testing.
