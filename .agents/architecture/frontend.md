# Frontend architecture (`frontend/`)

Next.js 16 (App Router, React 19, TypeScript). Read `frontend/AGENTS.md` and the docs in
`frontend/node_modules/next/dist/docs/` before using a Next.js API: this version differs from older
training data.

```
frontend/
├── proxy.ts                   # redirects "/" (and any path without a locale) to /<locale>/…
├── next.config.ts             # /api/* rewrite to the Go API
├── dictionaries/              # en.json, pt-BR.json — every user-facing string
├── lib/
│   ├── i18n.ts                # locales, negotiation, getDictionary()
│   ├── api.ts                 # the only module the browser uses to call the API
│   └── session.ts             # server-only: current user, forwards FOLEGOSID to the API
└── app/[lang]/                # every route lives under the locale segment
    ├── layout.tsx             # <html lang>, static params for each locale
    ├── page.tsx               # home: signed-in user (streamed in <Suspense>) or sign-in links
    ├── sign-in/, sign-up/     # auth screens
    └── _auth/                 # private folder: forms, field, redirect helper
```

- **Server Components by default**; `"use client"` only where interaction or browser APIs need it.
  Client components receive their strings as props from a server component's dictionary.
- **No hard-coded user-facing text**: every string comes from `dictionaries/`. `pt-BR.json` is typed
  against `en.json`, so a missing key fails the build.
- **API access only through `lib/api.ts`** (browser) and `lib/session.ts` (server).
  `api.ts` calls the same-origin `/api/*` and sends `Accept-Language` with the page's locale, so
  API messages match the page.
- **Auth:** forms are Client Components that write through `lib/api.ts` (the browser receives
  the HttpOnly `FOLEGOSID` cookie straight from the API). Server Components read the signed-in
  user with `getCurrentUser` from `lib/session.ts`; it reads cookies, so it always sits inside a
  `<Suspense>` boundary (Cache Components). See [spec 005](https://github.com/sahdoio/folego/issues/10).
- Mobile-first CSS Modules; no UI library until a spec justifies one.
