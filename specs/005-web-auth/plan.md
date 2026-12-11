# Implementation Plan: Web auth screens

**Spec**: [spec.md](spec.md) · **API contract**: [001 auth-api](../001-user-auth/contracts/auth-api.md)

## Technical context

- Next.js 16 App Router with Cache Components and Partial Prefetching (already enabled), React 19,
  TypeScript, CSS Modules. No new dependency.
- API unchanged: `POST /api/users`, `POST|GET|DELETE /api/session` (spec 001), problem+json
  errors translated by `Accept-Language` (spec 003).

## Decisions

- **Writes from the browser, through the proxy.** The forms are Client Components that call
  `lib/api.ts`, which posts to the same-origin `/api/*` rewrite. The Go API's `Set-Cookie`
  (`FOLEGOSID`, HttpOnly) reaches the browser directly, so the web app never handles the token.
  Server Actions were set aside: they would receive the cookie on the server and have to copy it
  into the response, duplicating the API's cookie policy.
- **Reads of the current user on the server.** `lib/session.ts` reads the `FOLEGOSID` cookie with
  `cookies()` and forwards it to `GET ${API_URL}/api/session`. It runs at request time, so every
  component that calls it sits inside a `<Suspense>` boundary (required by Cache Components). No
  `use cache: private`: the signed-in state must change the moment the user signs out.
- **Form state with `useActionState`.** It gives a `pending` flag (double-submit guard) and the
  last result (field errors, form error, typed values to restore after React resets the form).
- **After sign-in / sign-up / sign-out:** `router.replace` to the home page and `router.refresh()`
  so the server re-reads the session.
- **Signed-in users on `/sign-in` and `/sign-up`** are redirected home by a small Server Component
  inside the page's `<Suspense>`.
- **Messages:** API `detail` and `errors` are shown as returned (already translated for the
  page's locale). Only the network failure message comes from the dictionary.

## Constitution check

| Principle | How | ✅ |
|-----------|-----|----|
| I. Spec first | this spec | ✅ |
| II. Architecture | frontend reaches the API only through `lib/api.ts` (browser) and `lib/session.ts` (server) | ✅ |
| III. Native first | React `useActionState`, Next.js `cookies()`, CSS Modules; no library | ✅ |
| IV. Secure by default | token stays in the HttpOnly cookie; writes send `application/json`; no secret in the client | ✅ |
| V. Testable | quickstart walkthrough in both locales; lint and build | ✅ |
| VII. English code, translated product | every string in `dictionaries/{en,pt-BR}.json` | ✅ |

## Structure

```
frontend/
├── lib/
│   ├── api.ts                    # + signUp, logIn, logOut (browser, /api proxy)
│   └── session.ts                # getCurrentUser(locale): server, forwards FOLEGOSID
├── dictionaries/{en,pt-BR}.json  # + home.*, auth.*
└── app/[lang]/
    ├── page.tsx                  # home: static header + <Suspense><Account/></Suspense>
    ├── account.tsx               # server: greeting + sign-out, or sign-in / sign-up links
    ├── sign-out-button.tsx       # client
    ├── sign-in/page.tsx          # form page
    ├── sign-up/page.tsx          # form page
    └── _auth/                    # private folder (not a route)
        ├── sign-in-form.tsx      # client, useActionState
        ├── sign-up-form.tsx      # client, useActionState
        ├── field.tsx             # label + input + error, accessible
        ├── redirect-if-signed-in.tsx  # server
        └── auth.module.css
```
