# Verification Report Format

```markdown
# Verification Report: <change>

Verdict: PASS|FAIL|BLOCKED
Requirements: <passed>/<total>
Scenarios: <passed>/<total>
Tasks: <complete>/<total>

## Requirement Coverage
| Requirement | Scenarios | Implementation | Evidence | Result |

## Commands and Runtime Evidence
| Command or scenario | Exact result | Result |

## Strict TDD Audit
<cycle evidence result or Not enabled>

## Issues
<severity, evidence, affected requirement, and remediation needed>

## Archive Readiness
<ready or blocked with reasons>
```

A PASS requires every requirement and scenario to have executable evidence and no unresolved critical issue.
