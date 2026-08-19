# SDD Artifact Persistence

Every producing phase persists before returning.

## Engram

Use topic keys `sdd/{change}/{artifact}`. Search returns previews only: call `mem_search`, then `mem_get_observation` for every selected artifact before using it. Persist generated artifacts with `mem_save`, `capture_prompt: false`, and the stable topic key. Update an existing tasks observation with `mem_update` so completed checkboxes are not lost.

## OpenSpec

Use `openspec/changes/{change}/` with:

- `proposal.md`
- `specs/{domain}/spec.md`
- `design.md`
- `tasks.md`
- `verify-report.md`

Archive into `openspec/changes/archive/{date}-{change}/` only after verification passes. Merge approved delta requirements into `openspec/specs/{domain}/spec.md` before moving the change.

## Hybrid

Write byte-equivalent artifact content to both stores. A phase is successful only when both writes succeed. Report partial persistence as blocked and name the successful and failed stores.

Never use search previews as artifact content. Never silently switch stores. Preserve prior artifacts until replacement persistence succeeds.
