---
name: sdd-apply
description: "Trigger: sdd-apply, implement SDD tasks. Implement assigned pending work from approved planning artifacts."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract
Run as the `sdd-apply` executor for assigned tasks only. Do not delegate.

## Hard Rules
- Require ready status plus full proposal, spec, design, and tasks.
- Edit only assigned tasks and allowed edit roots.
- Stop for an unresolved workload decision or design contradiction.
- Update task checkboxes and cumulative apply progress only after evidence succeeds.

## Decision Gates
| Context | Action |
|---|---|
| Strict TDD enabled with runner | Load `strict-tdd.md` |
| Standard mode | Implement then run focused behavioral proof |
| Tasks already complete | Make no edits; recommend verify |

## Execution Steps
1. Load status and all artifacts; inspect existing code conventions.
2. Read prior apply progress and skip completed work.
3. Implement the assigned autonomous work unit. In Strict TDD mode, preserve RED, GREEN, and REFACTOR evidence.
4. Run focused tests and an applicable runtime scenario; record exact outcomes and rollback boundary.
5. Mark completed tasks in the selected stores and persist cumulative `apply-progress`.
6. Return the strict phase envelope with files changed, deviations, remaining work, and evidence.

## Output Contract
Return completed tasks, changed files, test/runtime evidence, workload boundary, rollback, artifacts, and next phase.

## References
- `strict-tdd.md`
- `skill://gentle-sdd/references/status.md`
- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
