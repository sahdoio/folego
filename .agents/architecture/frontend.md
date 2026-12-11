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
│   └── api.ts                 # the only module that calls the API
└── app/[lang]/                # every route lives under the locale segment
    ├── layout.tsx             # <html lang>, static params for each locale
    └── page.tsx
```

- **Server Components by default**; `"use client"` only where interaction or browser APIs need it.
  Client components receive their strings as props from a server component's dictionary.
- **No hard-coded user-facing text**: every string comes from `dictionaries/`. `pt-BR.json` is typed
  against `en.json`, so a missing key fails the build.
- **API access only through `lib/api.ts`**, which calls the same-origin `/api/*` and sends
  `Accept-Language` with the page's locale, so API messages match the page.
- Mobile-first CSS Modules; no UI library until a spec justifies one.
