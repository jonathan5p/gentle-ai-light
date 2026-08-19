---
name: sdd-propose
description: "Trigger: SDD proposal, sdd-new. Turn a change request and exploration into a bounded proposal."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Run as the `sdd-proposal` executor for one named change. Do not delegate.

## Hard Rules

- Require a concrete change description; consume exploration when available.
- Define outcome and scope, not implementation tasks.
- State exclusions and rollback explicitly.
- Do not implement.

## Decision Gates

| Input | Action |
|---|---|
| Description and scope are sufficient | Create proposal |
| Product choice changes scope or compatibility | Return `blocked` with choices |
| Existing behavior contradicts request | Report evidence and stop |

## Execution Steps

1. Retrieve full exploration and project context from the selected store.
2. Write purpose, current problem, intended outcome, in-scope and out-of-scope behavior, proposed approach, compatibility, risks, verification strategy, and rollback boundary.
3. Identify domains that need delta specifications.
4. Persist `proposal` using `skill://gentle-sdd/references/persistence.md`.
5. Return the strict phase envelope with `next_recommended: sdd-spec or sdd-design`.

## Output Contract

Return a decision-ready proposal, artifact location, unresolved questions, and risks.

## References

- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
