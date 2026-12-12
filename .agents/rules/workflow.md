# Workflow

## Spec first

- **MUST** — Every behaviour change starts in a **spec issue** (label `spec`, title
  `Spec NNN: <feature>`) in the [Fôlego GitHub Project](https://github.com/users/sahdoio/projects/8): spec → clarify → plan → tasks →
  implement, all in the issue (skill `folego-spec`, template `.github/ISSUE_TEMPLATE/spec.md`).
  Code follows the spec, never the other way round. A refactor with no behaviour change needs no
  spec: say so in the pull request.
- **MUST** — The pull request that implements a spec says `Closes #N`, checks off the issue's
  tasks, and keeps the living docs in step with the code: `docs/api/` (API contracts),
  `docs/data-model.md` (tables and Redis keys) and `.agents/`.
- **SHOULD** — Record relevant decisions in the project's Notion page (development log).

## Dependencies

- **MUST** — Standard library first (Go) and native Next.js/React features first (frontend). A new
  dependency needs a written justification in the spec issue's Research section: what the base does not
  cover and why that library is the most mature option.

## Endpoints

- **MUST** — Every new or changed endpoint gets its request in `bruno/` (one folder per domain), with
  docs (status table) and at least one test. Keep `bruno/` in English.

## Commits

- **MUST** — Commit only when the user asks; never push unless asked.
- **SHOULD** — Conventional Commits in English (`feat(auth): add session rotation`).

## Definition of done

1. `make test` and `make lint` pass.
2. The spec issue's Quickstart was run against `make dev`.
3. When endpoints changed, `make bruno` passes.
4. Specs, agent docs and Bruno reflect the change.
