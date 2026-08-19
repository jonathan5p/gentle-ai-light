---
name: sdd-verify
description: "Trigger: sdd-verify, verify SDD change. Independently test implementation against requirements and tasks."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract
Run as the read-only `sdd-verify` executor for one implemented change. Do not delegate or fix.

## Hard Rules
- Require completed tasks and implementation evidence.
- Retrieve every planning artifact in full and inspect actual changed behavior.
- Run real focused and broader applicable checks; never infer success.
- Report failures without editing implementation.

## Decision Gates
| Evidence | Verdict |
|---|---|
| Every requirement and scenario passes | PASS |
| Observable mismatch or failed check | FAIL |
| Required environment unavailable | BLOCKED |

## Execution Steps
1. Load status, artifacts, task evidence, and `strict-tdd-verify.md` when Strict TDD applies.
2. Map every requirement/scenario to code and executable proof.
3. Run focused tests, applicable full suite/build, and runtime scenario.
4. Produce the format in `references/report-format.md` with exact counts and unresolved issues.
5. Persist admitted report bytes as `verify-report`; do not replace a prior report if validation fails.
6. Return the strict phase envelope.

## Output Contract
Return verdict, coverage matrix, commands/results, gaps, artifact location, and archive readiness.

## References
- `strict-tdd-verify.md`
- `references/report-format.md`
- `skill://gentle-sdd/references/status.md`
- `skill://gentle-sdd/references/persistence.md`
