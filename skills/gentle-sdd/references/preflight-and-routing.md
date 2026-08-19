# SDD Preflight and Routing

## Four grouped choices

Ask these groups in this order and preserve every choice:

1. **Pace** — `Interactive`: pause after each phase; `Automatic`: continue across satisfied gates.
2. **Artifacts** — `OpenSpec`: versioned files; `Engram`: persistent observations; `Both`: write both stores.
3. **PRs** — `Ask me`: stop when the forecast exceeds the budget; `Single PR`: keep one work unit and require an explicit size exception above budget; `Auto`: split oversized work into chained work units.
4. **Review** — `400 lines`, `800 lines`, or `Other`. `Other` requires a positive integer follow-up.

Canonical session block:

```yaml
SDD Session Preflight:
  execution_mode: interactive|auto
  artifact_store: openspec|engram|hybrid
  delivery_strategy: ask-on-risk|single-pr|auto-chain
  review_budget_lines: <positive integer>
```

Existing files never replace this session decision. If all four answers were already supplied, record the block without asking again.

## Dependency graph

`init -> explore -> proposal -> [spec || design] -> tasks -> apply -> verify -> archive`

Spec and design may run in parallel only after proposal exists and neither needs the other's unfinished content. Tasks require both. Apply requires a workload decision and safe edit roots. Verify is independent from apply and never edits implementation. Archive requires complete tasks plus a passing report.
