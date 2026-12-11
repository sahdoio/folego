# Rule 1 — Language: English, always

- **MUST** — Everything written in the repository is in **English**, with no exceptions:
  - code identifiers, comments, log messages, error strings;
  - test names and failure messages;
  - commit messages and PR descriptions;
  - SQL;
  - all Markdown: `AGENTS.md`, `.agents/` rules and architecture docs, skills, specs, plans,
    research, the constitution, `SETUP.md`;
  - the Bruno collection (names, docs, tests);
  - configuration and scripts.
- **MUST** — Text an end user reads (API error messages, screens) is never hard-coded in code. It is
  a **translation key** resolved through the translation catalogs, which ship in **English (`en`)**
  and **Brazilian Portuguese (`pt-BR`)**. See [i18n.md](../architecture/i18n.md).
- **MUST** — A new key is added to every catalog in the same change; tests fail when the catalogs
  drift apart.
- The only Portuguese in the repository lives in the `pt-BR` catalogs:
  `backend/internal/shared/infra/i18n/locales/pt-BR.json` and `frontend/dictionaries/pt-BR.json`.
- Conversations with the user may be in Portuguese. Whatever lands in a file follows this rule, even
  when the request was written in Portuguese: translate it, don't copy it.
