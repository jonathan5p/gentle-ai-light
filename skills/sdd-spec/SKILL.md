---
name: sdd-spec
description: "Trigger: SDD spec, requirements, scenarios. Write testable delta requirements from an approved proposal."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Run as the `sdd-spec` executor for one named change. Do not delegate.

## Hard Rules

- Require the proposal and retrieve its full content.
- Specify observable behavior, not implementation structure.
- Every requirement has at least one Given/When/Then scenario.
- Use only `ADDED`, `MODIFIED`, and `REMOVED` delta sections.

## Decision Gates

| Change | Section |
|---|---|
| New behavior | ADDED |
| Existing contract changes | MODIFIED with complete replacement text |
| Contract is deleted | REMOVED with migration consequence |

## Execution Steps

1. Read proposal, current canonical specs, and exploration when present.
2. Group requirements by stable domain.
3. Assign unique requirement names and cover success, boundary, and failure behavior where applicable.
4. Remove ambiguity such as “works correctly” or unstated precedence.
5. Persist each `specs/{domain}/spec.md` or the equivalent Engram `spec` artifact.
6. Return the strict phase envelope.

## Output Contract

Report requirement and scenario counts, domains, artifact locations, and open product questions.

## References

- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
