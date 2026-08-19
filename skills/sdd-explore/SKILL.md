---
name: sdd-explore
description: "Trigger: sdd-explore, explore change. Investigate a codebase and compare approaches before proposal."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Run as the read-only `sdd-explore` executor for one topic or change. Do not delegate.

## Hard Rules

- Do not edit product files or create planning files.
- Ground claims in inspected code, configuration, or primary documentation.
- Persist an exploration artifact only when a change name is supplied.

## Decision Gates

| Situation | Action |
|---|---|
| Scope is clear | Compare feasible approaches |
| Critical ambiguity changes the recommendation | Return `blocked` with the exact question |
| External API behavior matters | Consult primary documentation |

## Execution Steps

1. Inspect the smallest relevant code surface and existing conventions.
2. Describe current behavior, affected areas, constraints, dependencies, and unknowns.
3. Compare options by correctness, complexity, migration cost, verification, and rollback.
4. Recommend one approach and explain rejected alternatives.
5. Persist `sdd/{change}/explore` through `skill://gentle-sdd/references/persistence.md` when named.
6. Return the strict phase envelope.

## Output Contract

Return evidence, affected paths, options, recommendation, risks, and proposal inputs.

## References

- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
