# Stage 1001 — Streaming async script fetch completions

## Goal

Replace the all-results barrier for concurrent external async scripts with completion streaming. The navigation goroutine must process each completed resource as it becomes available while fetch workers remain isolated from navigation and JavaScript state.

## Implementation

- Added `startAsyncScriptResourceFetches`, which starts a bounded worker pool and exposes a completion channel plus a coordinator completion channel.
- Each worker publishes its completed fetch immediately; the channel preserves practical completion-arrival order.
- The navigation goroutine consumes results individually, commits the resource, and runs the script through the event-loop task path before waiting for slower siblings.
- Aggregate source-byte reservation remains synchronized across workers.
- Early navigation/script failure cancels the execution context, drains the result stream, and waits for the coordinator so workers are joined.
- Kept the existing batch-returning fetch helper for its direct callers and compatibility tests.
- Added a streaming regression to the existing `page_pipeline_test.go`; no new test file was added.

## Boundaries

- Parser-blocking scripts still run before async completion tasks are consumed, preserving parser execution ordering.
- The event loop is currently driven synchronously by navigation; there is no general-purpose blocking event-loop pump.
- Promise reactions and JavaScript `queueMicrotask` are not yet connected to the Go microtask queue.

## Validation

- [x] Stream one completed fetch before a slower sibling finishes.
- [x] Preserve bounded worker count and aggregate source budget.
- [x] Keep resource commit and JavaScript execution on the navigation goroutine.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix demonstrated failures.
