# Stage 1008 — Script failure isolation and element error events

**Status: PLAN RECORDED; IMPLEMENTATION NOT STARTED.**

## Finding

The current navigation script scheduler returns a navigation error when an external async script fetch fails, when an async completion cannot be committed, or when script execution fails. The same fail-fast path is used for parser-blocking and deferred classic scripts. This couples an individual script failure to candidate navigation failure and prevents later scripts and document lifecycle events from progressing.

Browser script processing treats an individual classic-script fetch or execution failure as a script error. It reports the failure through the script element's error event and continues the applicable parser/defer/async scheduling path; cancellation, Runtime-owner shutdown, resource-budget exhaustion, and invalid candidate state remain navigation-fatal conditions.

## Scope and acceptance criteria

- [ ] Define a typed distinction between recoverable classic-script failures and fatal navigation/runtime failures; do not classify cancellation, owner shutdown, aggregate/per-resource budget violations, or candidate-integrity failures as recoverable.
- [ ] Dispatch a non-bubbling `error` event at the originating script element for recoverable external fetch and execution failures, using the existing Runtime-owner EventTarget path.
- [ ] Keep async fetch failures isolated to their own script: account for every completed worker, preserve completion-order processing, join all workers, and continue waiting for other async scripts.
- [ ] Continue later parser-blocking and deferred classic scripts after a recoverable script error while preserving their required ordering.
- [ ] Ensure a failed script is not appended as successfully executed in candidate script diagnostics; retain a bounded, inspectable error record if the existing page resource-error model is suitable.
- [ ] Preserve DOMContentLoaded and window load progression after recoverable script failures; verify load still waits for all external async fetches to settle.
- [ ] Add colocated regression cases to `page_pipeline_test.go`: async fetch rejection with a successful sibling, parser-blocking execution exception followed by a later script, defer fetch failure followed by later defer execution, error-event target/type/bubbling behavior, and fatal cancellation/budget controls.
- [ ] Keep tests in the existing consolidated test file; do not create a separate test file for this stage.
- [ ] Run focused script/event tests, `CGO_ENABLED=0 go test ./...`, race tests, `CGO_ENABLED=0 go vet ./...`, and exact-head Ubuntu/macOS/Windows CI. Fix failures and continue.

## Explicit non-goals

This stage does not add module scripts, dynamic import, full browser console formatting, source maps, or complete WHATWG task-source scheduling. It does not make resource-budget or navigation cancellation failures recoverable.

## Dependencies

- Stage 1006 Runtime Owner and EventTarget dispatch.
- Stage 1007 async completion pumping, worker joining, and shared source budgets.

## Progress record

- 2026-12-21: Audited `javascript.go` async completion and script execution paths. The current implementation returns immediately on individual async fetch/commit/execution errors and on parser-blocking/defer script execution errors. Recorded this stage to separate recoverable script errors from navigation-fatal infrastructure failures before changing scheduling behavior.
