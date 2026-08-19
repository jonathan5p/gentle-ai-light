# SDD Task Result Envelope

Every phase executor returns final text in this exact shape after persistence:

```yaml
status: success|partial|blocked
executive_summary: <one to three sentences>
detailed_report: <optional phase details>
artifacts:
  - <topic key or path>
next_recommended: <phase|none>
risks:
  - <risk or None>
skill_resolution: injected|registry|direct|none
```

The final text must end with `## Key Learnings` and one to five numbered, factual sentences.

The parent accepts `success` only when required artifacts exist in the selected store and the next phase's dependencies are satisfied. Empty output, invalid status, missing required keys, claimed-but-absent artifacts, or contradictory task counts is `blocked`. Record the failure, keep the current phase pending, do not dispatch another phase, and ask the user how to proceed.
