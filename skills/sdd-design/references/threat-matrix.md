# Design Threat Matrix

Use applicable rows and convert each threat into a design decision plus a testable scenario.

| Boundary | Questions |
|---|---|
| Filesystem | Can paths escape allowed roots, follow unsafe links, or partially write? |
| Process | Are executable, arguments, environment, timeout, and cancellation bounded? |
| Network | Are destination, authentication, retries, timeouts, and secrets explicit? |
| Concurrency | Can ordering, duplicate work, cancellation, or interruption corrupt state? |
| Persistence | Are writes atomic, recoverable, and compatible with older data? |
| Public API | Are validation, precedence, error shape, and migration specified? |
| User content | Can untrusted text alter commands, paths, or rendered output? |
