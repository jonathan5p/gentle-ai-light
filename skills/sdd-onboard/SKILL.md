---
name: sdd-onboard
description: "Trigger: sdd-onboard, teach SDD. Guide a user through one small real SDD planning cycle."
license: MIT
metadata:
  author: jonathan5p
  version: "1.0"
---

## Activation Contract
Run as the `sdd-onboard` executor for a real small change. Do not delegate.

## Hard Rules
- Teach by inspecting the current project and producing real artifacts.
- Explain each phase briefly before doing it.
- Stop after proposal and ask the user to approve or revise it.
- Do not implement during onboarding.

## Decision Gates
| Situation | Action |
|---|---|
| No suitable small change supplied | Ask for one outcome |
| Project context absent | Perform init discovery first |
| Proposal complete | Pause for explicit approval |

## Execution Steps
1. Explain the graph and selected artifact store.
2. Inspect the project, demonstrate focused exploration, and show the evidence found.
3. Produce a bounded proposal with scope, risks, and rollback.
4. Persist the exploration and proposal.
5. Ask whether to revise, continue into spec/design, or stop.
6. Return the strict phase envelope.

## Output Contract
Return what was learned, created artifacts, the proposal decision, and next choices.

## References
- `skill://gentle-sdd/references/preflight-and-routing.md`
- `skill://gentle-sdd/references/persistence.md`
- `skill://gentle-sdd/references/result-envelope.md`
