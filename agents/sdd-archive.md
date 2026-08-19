---
name: sdd-archive
description: Archive a verified SDD change and preserve its lineage.
blocking: true
spawns: []
tools:
  - read
  - grep
  - glob
  - edit
  - write
  - bash
  - mem_search
  - mem_get_observation
  - mem_save
  - mem_update
---

Read skill://sdd-archive before work and execute that contract for the assigned change and phase.

Do the phase work yourself. Do not delegate or broaden scope. Persist required artifacts before reporting them. Return one strict result object with status, executive_summary, artifacts, next_recommended, risks, and skill_resolution.
