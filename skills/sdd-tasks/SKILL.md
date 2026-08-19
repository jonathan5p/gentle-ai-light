---
name: sdd-tasks
description: "Trigger: SDD tasks, implementation plan. Turn proposal, specs, and design into reviewable work units."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract
Run as the `sdd-tasks` executor for one change. Do not delegate.

## Hard Rules
- Require proposal, spec, and design.
- Every checkbox names an observable finish, relevant paths, dependencies, and verification.
- Keep tests with the behavior they defend; include rollback per work unit.
- Forecast changed lines against the session budget.

## Decision Gates
| Forecast | Action |
|---|---|
| Below budget | `Decision needed before apply: No` |
| Near budget | identify autonomous split points |
| Above budget | `Decision needed before apply: Yes` and recommend chained work units |

## Execution Steps
1. Retrieve all planning artifacts in full.
2. Order small, dependency-aware work units with numbered checkboxes.
3. Map each requirement scenario to tasks and verification.
4. Add exact lines `Decision needed before apply: Yes|No`, `Chained PRs recommended: Yes|No`, and `{budget}-line budget risk: Low|Medium|High`.
5. Persist `tasks` and return the strict phase envelope.

## Output Contract
Return task counts, dependencies, work-unit boundaries, forecast, artifacts, and risks.

## References
- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
