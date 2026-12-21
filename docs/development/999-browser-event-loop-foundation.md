# Stage 999 — Browser event-loop foundation

## Goal

Introduce a navigation-goroutine-owned task scheduler with explicit task and microtask queues. Keep JavaScript Runtime access serialized and provide a stable place to connect resource completion and DOM events in later stages.

## Implementation

- Added `browserEventLoop` with FIFO task and microtask queues.
- Each task is followed by a microtask checkpoint; microtasks added during a checkpoint are drained before the next task.
- Added cancellation checks, nil-work validation, closed-queue rejection, task error propagation, and a bounded checkpoint to prevent infinite microtask starvation.
- Kept the queue single-owner and lock-free. Network workers must hand completion work back to the navigation goroutine.
- Routed resumable parser-blocking script execution through the event-loop task queue.
- Kept tests in `page_pipeline_test.go`.

## Explicit boundaries

- The current Goja adapter does not yet expose Promise reactions or JavaScript `queueMicrotask` into this Go queue.
- The main document-wide `executeDocumentScripts` phase scheduler has not yet been converted into a continuously running event loop.
- Async resource completion is not yet dispatched as a task while parser execution is progressing.
- Timers, DOM event dispatch, rendering opportunities, and full HTML parser pause/resume are not implemented by this stage.

## Validation

- [x] FIFO task ordering and task-created task behavior.
- [x] Microtask checkpoint ordering, including nested microtasks.
- [x] Cancellation, task error, nil input, and closed queue behavior.
- [x] Parser-blocking session executes scripts through event-loop task checkpoints.
- [ ] Focused/full Go tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
