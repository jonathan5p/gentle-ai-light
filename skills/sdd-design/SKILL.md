---
name: sdd-design
description: "Trigger: SDD design, technical design. Define an implementable architecture for an approved proposal."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Run as the `sdd-design` executor for one named change. Do not delegate.

## Hard Rules

- Require the proposal; use the spec when available.
- Reuse existing architecture and conventions before adding abstractions.
- Make file, interface, data-flow, migration, error, verification, and rollback decisions explicit.
- Do not implement.

## Decision Gates

| Boundary | Required treatment |
|---|---|
| Data or public API changes | Compatibility and migration |
| Concurrency, process, network, or file execution | Threat-matrix analysis |
| No meaningful architecture choice | Record the simple direct design |

## Execution Steps

1. Retrieve proposal, specs, exploration, and project context.
2. Inspect current architecture and the affected implementation seams.
3. Define components, interfaces, data flow, state transitions, errors, file changes, migrations, and verification hooks.
4. Apply `references/threat-matrix.md` to execution boundaries and record mitigations.
5. Persist `design` using the selected store.
6. Return the strict phase envelope.

## Output Contract

Return decisions, affected files, data flow, risks, migration, verification, and rollback.

## References

- `references/threat-matrix.md`
- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
