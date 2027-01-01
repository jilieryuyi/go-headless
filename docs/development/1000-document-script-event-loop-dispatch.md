# Stage 1000 — Document script event-loop dispatch

## Goal

Ensure every script execution path uses the navigation-owned event-loop abstraction rather than calling the script executor directly. Keep resource fetch workers isolated from JavaScript and navigation-visible mutations.

## Implementation

- `executeDocumentScripts` now selects the persistent parser session's event loop when available, or creates a navigation-local loop otherwise.
- The common script execution closure enqueues each parser-blocking, async, and deferred classic script as a task and runs one event-loop turn.
- Every script task receives the same bounded execution context used by navigation.
- Task errors are reported with the existing script URL/inline-script context.
- Async resource workers remain fetch-only; fetched resources are committed and their scripts executed on the navigation goroutine through the event-loop task path.
- No new test file was created; existing integrated script scheduling and parser-session tests remain colocated in `page_pipeline_test.go`.

## Boundaries

- Async scripts are still dispatched after the current batch fetch coordinator has completed; this stage does not yet deliver each completion while other fetches are pending.
- Goja Promise reactions and JavaScript `queueMicrotask` are not yet bridged to the Go microtask queue.
- Timer tasks, DOM event tasks, and rendering opportunities are not implemented.

## Validation

- [x] All `executeDocumentScripts` script classes share the event-loop task dispatch path.
- [x] Parser-session execution continues to use its persistent event loop.
- [x] Existing tests cover parser-blocking, async completion ordering, defer ordering, and parser-session queue draining.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
