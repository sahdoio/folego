# Workflow

## Spec first

- **MUST** — Every behaviour change starts in a spec under `specs/NNN-name/`
  (`/speckit-specify` → `/speckit-clarify` → `/speckit-plan` → `/speckit-tasks` → `/speckit-implement`).
  Code follows the spec, never the other way round. A refactor with no behaviour change updates the
  affected `plan.md` files instead.
- **MUST** — Keep the spec's contracts (`contracts/`), `data-model.md` and `quickstart.md` in step with
  the code.
- **SHOULD** — Record relevant decisions in the project's Notion page (development log).

## Dependencies

- **MUST** — Standard library first (Go) and native Next.js/React features first (frontend). A new
  dependency needs a written justification in the feature's `research.md`: what the base does not
  cover and why that library is the most mature option.

## Endpoints

- **MUST** — Every new or changed endpoint gets its request in `bruno/` (one folder per domain), with
  docs (status table) and at least one test. Keep `bruno/` in English.

## Commits

- **MUST** — Commit only when the user asks; never push unless asked.
- **SHOULD** — Conventional Commits in English (`feat(auth): add session rotation`).

## Definition of done

1. `make test` and `make lint` pass.
2. The feature's `quickstart.md` was run against `make dev`.
3. When endpoints changed, `make bruno` passes.
4. Specs, agent docs and Bruno reflect the change.
