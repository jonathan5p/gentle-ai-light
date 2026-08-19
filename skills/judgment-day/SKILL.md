---
name: judgment-day
description: "Trigger: judgment day, dual review, adversarial review, juzgar. Run explicit blind dual review with at most two scoped fix rounds."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Load only when the user explicitly requests Judgment Day for a concrete target. Judgment Day is independent from SDD and issues no receipt or delivery authority.

## Hard Rules

- Freeze one complete immutable target and give identical scope and criteria to both judges.
- Launch exactly `jd-judge-a` and `jd-judge-b` blindly and in parallel through OMP `task`.
- Wait for both complete results. Use zero refuters.
- Merge findings by concrete location and impact. Fix only severe findings confirmed by both judges.
- Ask before the first correction. Launch only `jd-fix-agent` after consent.
- Re-run both judges only against the frozen findings and fix delta. Permit at most two fix/re-judge rounds.
- WARNING and SUGGESTION findings remain informational. Contradictions or surviving severe findings escalate.

## Decision Gates

| Condition | Action |
|---|---|
| Target is unclear | Ask one scope question and stop. |
| Both judges confirm severe impact | Ask before correction. |
| Only one judge reports it | Record as suspect; do not fix. |
| Judges contradict | Escalate for human decision. |
| Severe issue remains after round two | Stop with `ESCALATED`. |
| No confirmed severe issue remains | Return `APPROVED`. |

## Execution Steps

1. Resolve matching project skills and pass the same paths to both judges and the fixer.
2. Freeze target identity and launch the two judge tasks in one parallel batch.
3. Merge and persist a findings ledger in the chosen SDD artifact store or inline when no store is active.
4. Ask before correction, run the scoped fixer, and capture its immutable delta.
5. Re-run both judges over the ledger and delta. Repeat once at most.
6. Return target identity, counts, rounds, artifact references, and exactly `JUDGMENT: APPROVED` or `JUDGMENT: ESCALATED`.

## References

- `references/prompts-and-formats.md`
