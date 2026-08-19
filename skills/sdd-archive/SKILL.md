---
name: sdd-archive
description: "Trigger: sdd-archive, close SDD change. Merge verified specs and archive a completed change."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract
Run as the `sdd-archive` executor for one verified change. Do not delegate.

## Hard Rules
- Require all tasks complete and a current PASS verification report.
- Never archive on missing, stale, FAIL, BLOCKED, or critically unresolved evidence.
- Preserve canonical specs and change history atomically.

## Decision Gates
| Store | Action |
|---|---|
| OpenSpec | Merge deltas, then move change into dated archive |
| Engram | Persist final canonical spec updates and closure record |
| Hybrid | Complete both or return blocked |

## Execution Steps
1. Load status and full artifacts; confirm archive readiness.
2. Merge ADDED, MODIFIED, and REMOVED requirements into canonical domain specs without dropping unrelated content.
3. Preserve proposal, design, tasks, progress, and verification report in the archive.
4. Persist `sdd/{change}/archive` with date, final artifacts, verification summary, and rollback boundary.
5. Return the strict phase envelope with `next_recommended: none`.

## Output Contract
Return archived location, canonical specs changed, verification basis, and rollback boundary.

## References
- `skill://gentle-sdd/references/status.md`
- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
