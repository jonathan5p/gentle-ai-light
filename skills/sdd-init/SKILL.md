---
name: sdd-init
description: "Trigger: sdd-init, initialize SDD. Detect project context, test capabilities, and Strict TDD readiness."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Run as the `sdd-init` phase executor for one project. Do not delegate.

## Hard Rules

- Inspect real project files and commands; do not guess the stack or test runner.
- Do not modify product code.
- Enable Strict TDD only when a runnable test framework exists.
- Persist the same context in the selected artifact store.

## Decision Gates

| Evidence | Result |
|---|---|
| Test runner and test layout found | `strict_tdd: true` |
| No runnable test framework | `strict_tdd: false` with reason |
| Existing configuration conflicts with observed files | `blocked` and report conflict |

## Execution Steps

1. Load `skill://gentle-sdd/references/persistence.md` and `references/init-details.md`.
2. Detect languages, frameworks, package managers, source roots, test runner, focused/full test commands, formatting, build, and repository conventions.
3. Record allowed project root and any linked read-only context.
4. In OpenSpec or hybrid mode, create or update `openspec/config.yaml` without overwriting user-owned rules. In Engram or hybrid mode, persist `sdd-init/{project}` and `sdd/{project}/testing-capabilities`.
5. Create or refresh `.atl/skill-registry.md` only from discovered project skills.
6. Return the strict phase envelope.

## Output Contract

Report detected stack, commands, Strict TDD decision, artifact locations, and blockers.

## References

- `references/init-details.md`
- `skill://gentle-sdd/references/result-envelope.md`
