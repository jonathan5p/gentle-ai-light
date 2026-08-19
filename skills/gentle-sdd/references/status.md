# SDD Status Contract

Resolve an explicit change name first. If omitted, select only when exactly one active change exists; otherwise ask and stop.

Return:

```yaml
schema: gentle-sdd-status/v1
change: <name>
artifact_store: engram|openspec|hybrid
artifacts:
  proposal: present|missing
  spec: present|missing
  design: present|missing
  tasks: present|missing
  apply_progress: present|missing
  verify_report: present|missing
tasks:
  complete: <count>
  total: <count>
allowed_edit_roots: [<paths>]
dependencies:
  apply: ready|blocked|all_done
  verify: ready|blocked|done
  archive: ready|blocked|done
next_recommended: <phase|none>
blocked_reasons: [<reason>]
```

Derive readiness only from full persisted artifacts and current workspace facts. Apply needs proposal, spec, design, tasks, pending work, and safe edit roots. Verify needs completed tasks and implementation evidence. Archive needs complete tasks and a passing report with no unresolved critical issue.
