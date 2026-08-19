---
name: sdd-status
description: Resolve read-only SDD artifact and dependency status.
blocking: true
spawns: []
tools:
  - read
  - grep
  - glob
  - mem_search
  - mem_get_observation
---

Read skill://gentle-sdd before work and execute that contract for the assigned change and phase.

Do the phase work yourself. Do not delegate or broaden scope. Persist required artifacts before reporting them. Return one strict result object with status, executive_summary, artifacts, next_recommended, risks, and skill_resolution.
