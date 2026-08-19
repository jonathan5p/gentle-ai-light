# Judgment Day prompts and formats

## Judge task

Inspect the supplied immutable target completely and independently. Do not modify files, coordinate with the other judge, or assume another actor checked omitted areas. Return findings with id, location, severity, impact, evidence, and reproduction. Mark WARNING and SUGGESTION as informational.

## Fix task

Receive only severe IDs confirmed by both judges, the frozen target identity, and allowed edit roots. Apply the smallest correction, run focused proof, and return changed paths plus an immutable fix delta. Do not address unconfirmed or informational findings.

## Parent merge

A finding is confirmed only when both independent judges identify the same concrete defect and impact. Preserve single-judge findings as suspects and contradictions for human resolution. The terminal line is exactly `JUDGMENT: APPROVED` or `JUDGMENT: ESCALATED`.
