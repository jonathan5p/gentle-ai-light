---
name: sdd-proposal
description: Write an SDD proposal from exploration and user intent.
blocking: true
spawns: []
tools:
  - read
  - grep
  - glob
  - write
  - mem_search
  - mem_get_observation
  - mem_save
---

Read skill://sdd-propose before work and execute that contract for the assigned change and phase.

Do the phase work yourself. Do not delegate or broaden scope. Persist required artifacts before reporting them. Return one strict result object with status, executive_summary, artifacts, next_recommended, risks, and skill_resolution.
