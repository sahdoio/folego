---
name: folego-spec
description: Write, refine, plan and close Fôlego specs, which live as GitHub issues (label `spec`) in the Folego GitHub Project. Use before any behaviour change, when the user asks for a new feature or spec, to clarify a spec, to add its plan, research, quickstart or tasks, to move it between Todo / In Progress / Done, or to find what a spec says.
---

# Specs on GitHub Projects

Every behaviour change starts as a **spec issue** in `sahdoio/folego`, tracked in the
[Folego project](https://github.com/users/sahdoio/projects/8) (user project number 8, owner
`sahdoio`). The issue holds everything: spec, plan, research, quickstart and tasks. Principles:
`.agents/principles.md`. Everything is in English, even when the request is in Portuguese.

Living technical docs stay in the repository and are updated by the pull request, not the issue:
`docs/api/` (API contracts), `docs/data-model.md` (tables and Redis keys), `.agents/`.

## Find specs

```bash
gh issue list --label spec --state all
gh issue view 6                                   # a spec, with its plan and tasks
gh project item-list 8 --owner sahdoio            # status of every item
```

Numbering: the next spec is the highest `Spec NNN` in the titles plus one.

## 1. Specify

- Write the body in a scratch file from `.github/ISSUE_TEMPLATE/spec.md` (drop its front matter).
  - User stories are independently testable and prioritized (P1, P2…).
  - Requirements say *what*, not *how*; success criteria are measurable.
  - Put anything unclear under **Open questions**. At most five; ask the user about the ones that
    change scope or behaviour, and make a reasonable default for the rest.
- Create it and add it to the project:

  ```bash
  url=$(gh issue create --title "Spec 006: <feature>" --label spec --body-file /path/body.md)
  gh project item-add 8 --owner sahdoio --url "$url"
  ```

## 2. Clarify

Answer each open question in the issue body (edit it, do not leave answers only in comments), then
remove the section: `gh issue edit N --body-file /path/body.md`.

## 3. Plan, research, quickstart, tasks

Append these sections to the issue body:

- **Plan**: technical context, decisions with their reasons, a principles check (one row per
  principle in `.agents/principles.md`), and the file structure it touches.
- **Research**: only when a dependency or a non-obvious choice needs justifying (principle III).
- **Quickstart**: the walkthrough that proves each user story (`make dev`, `curl`, browser), in
  both locales when text is involved.
- **Tasks**: `- [ ] T001 …` checkboxes, in order, `[P]` for tasks that can run in parallel, `[US1]`
  for the story they serve. Add a final task for tests, lint, Quickstart and docs.

Before implementing, read the spec and plan back against the principles; fix contradictions in the
issue first.

## 4. Implement

- Set the item to In Progress:

  ```bash
  pid=$(gh project view 8 --owner sahdoio --format json -q .id)
  field=$(gh project field-list 8 --owner sahdoio --format json -q '.fields[] | select(.name=="Status")')
  item=$(gh project item-list 8 --owner sahdoio --format json -q '.items[] | select(.content.number==N) | .id')
  gh project item-edit --project-id "$pid" --id "$item" \
    --field-id "$(jq -r .id <<<"$field")" \
    --single-select-option-id "$(jq -r '.options[] | select(.name=="In Progress") | .id' <<<"$field")"
  ```

- Work on a branch named `NNN-short-name`; backend work follows the `folego-feature` skill.
- Check tasks off in the issue as they land. The pull request says `Closes #N`; merging it closes
  the issue and the project moves it to Done.

## Changing a shipped behaviour

Open a new spec issue that links the old one ("Changes #6"). Refactors with no behaviour change need
no spec: note them in the pull request and update the living docs.
