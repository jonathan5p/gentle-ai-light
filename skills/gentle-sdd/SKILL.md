---
name: gentle-sdd
description: "Trigger: SDD, spec-driven change, sdd-new, sdd-ff, sdd-continue. Coordinate a complete OMP SDD workflow."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract

Activate only when the user explicitly requests SDD or invokes an SDD command. This skill is the parent coordinator; phase agents are executors.

## Hard Rules

- Before any phase, collect one four-group preflight with OMP `ask`: Pace (`Interactive` or `Automatic`), Artifacts (`OpenSpec`, `Engram`, or `Both`), PRs (`Ask me`, `Single PR`, or `Auto`), and Review (`400 lines`, `800 lines`, or a positive custom number). Ask all groups together when representable; otherwise present the complete grouped choices and stop.
- Map the answers to `interactive|auto`, `openspec|engram|hybrid`, `ask-on-risk|single-pr|auto-chain`, and `review_budget_lines`.
- Keep the preflight for the session and pass it to every phase.
- Use OMP `task` for phase work. Every executor has `spawns: []`; only this parent dispatches agents.
- Track the active phase and pending decisions with OMP `todo`.
- Use grouped `ask` for user decisions. Never infer an ambiguous change name, artifact store, workload exception, or destructive archive choice.
- Require the strict phase result envelope from every task. A missing or malformed envelope is blocked; do not launch the next phase.
- Do not start Judgment Day automatically. It is a separate, explicit workflow.

## Decision Gates

| Request | Route |
|---|---|
| New change | preflight -> `sdd-init` guard -> `sdd-explore` -> `sdd-proposal` |
| Fast-forward planning | proposal -> (`sdd-spec` and `sdd-design`, parallel when independent) -> `sdd-tasks` |
| Continue | resolve status, then run exactly the next ready phase |
| Apply | require proposal, spec, design, tasks, safe edit roots, and workload decision |
| Verify | require completed implementation evidence; verifier never fixes |
| Archive | require completed tasks and a passing verification report |
| Status or sync | dispatch only `sdd-status` or `sdd-sync` |

Full graph: `init -> explore -> proposal -> [spec || design] -> tasks -> apply -> verify -> archive`. `onboard` demonstrates one small cycle and pauses after proposal approval.

## Execution Steps

1. Resolve project and active change; run `sdd-init` first when project context is absent.
2. Load `references/preflight-and-routing.md`, `references/persistence.md`, `references/status.md`, and `references/result-envelope.md`.
3. Select exactly one ready phase and dispatch its named task agent with change name, project, preflight, artifact references, allowed edit roots, and exact requested scope.
4. Validate the returned envelope and persisted artifacts before updating `todo` or advancing.
5. In interactive pace, summarize and ask before the next phase. In automatic pace, advance only across satisfied gates; stop for every user decision or blocker.

## Output Contract

Return current change, completed phase, artifact locations, task progress, next ready phase, blockers, risks, and any user decision required.

## References

- `references/preflight-and-routing.md`
- `references/persistence.md`
- `references/status.md`
- `references/result-envelope.md`
