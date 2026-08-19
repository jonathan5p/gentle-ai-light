# Strict TDD Apply Contract

For each behavior:

1. **Safety net**: run focused existing tests; stop on a pre-existing failure.
2. **RED**: write the smallest behavioral test first and execute it. Record the expected failure and why it proves the missing behavior.
3. **GREEN**: write only enough production code to pass; execute the focused test and record exact output.
4. **TRIANGULATE**: cover a distinct boundary or failure path unless the change is purely structural; record any justified omission.
5. **REFACTOR**: improve structure without changing behavior, then rerun the focused test.

Never change a test merely to match an incorrect implementation. Assertions must execute production behavior, compare a specific result, and fail for a plausible implementation defect.

Record a table with Task, Test, Layer, Safety Net, RED, GREEN, Triangulation, and Refactor. A task without complete evidence remains incomplete.
