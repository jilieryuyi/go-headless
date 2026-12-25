# Stage 997 — Async script scheduler integration

## Goal

Connect the bounded async fetch worker pool to document script execution while keeping JavaScript single-threaded and navigation side effects serialized.

## Implementation

- Start opted-in async external-script fetches before executing parser-blocking scripts, allowing network I/O to overlap with parser-blocking JavaScript.
- Keep all fetch worker activity outside the Goja Runtime and navigation candidate.
- After parser-blocking execution, commit successful async responses on the navigation goroutine and execute async scripts in fetch-completion order.
- Keep defer scripts until after parser-blocking and async-class work, preserving document order within the defer class.
- Preserve sequential behavior for custom fetchers that do not explicitly opt in to concurrent fetching.
- Enforce a shared aggregate source-byte reservation across concurrent async external script responses, in addition to per-resource and navigation budgets.
- Cancel and join the async fetch coordinator if parser-blocking execution exits early.
- Treat inline classic scripts as parser-ordered work; async/defer attributes do not turn inline scripts into network tasks.

## Tests

- Add a colocated integration test proving parser-blocking execution precedes async scripts, async execution follows fetch-completion order, and defer execution follows async work.
- Retain lower-level tests for worker concurrency, completion ordering, opt-in, and candidate isolation.

## Known limitation

This remains a synchronous navigation scheduler rather than a full browser event loop. Async scripts are executed after the parser-blocking phase completes; it does not yet dispatch each completion as soon as the event loop becomes available. The current HTML tree is already built before this script phase, and this stage does not implement incremental HTML tree construction or browser-accurate parser pause/resume.

## Validation

- [x] Wire async external fetches into the script execution path.
- [x] Keep JavaScript execution and navigation-visible commits on the navigation goroutine.
- [x] Add aggregate byte reservation for concurrent async script source.
- [x] Cancel and join workers on early exit.
- [x] Keep defer execution after async work and in document order.
- [x] Add integration coverage for completion-order execution.
- [ ] Focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
