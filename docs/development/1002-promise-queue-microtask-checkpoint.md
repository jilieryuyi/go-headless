# Stage 1002 — Promise and queueMicrotask checkpoint integration

## Goal

Connect the repository-local JavaScript runtime's Promise job queue to the navigation-owned event-loop turn, and expose browser-style `queueMicrotask` with the same FIFO semantics.

## Implementation

- Corrected the runtime import to use the repository-local `js` package. The project intentionally removed the external `github.com/dop251/goja` module in Stage 997-era dependency cleanup; the navigation script layer must not reintroduce it.
- Added `installBrowserEventLoopBindings`, which registers the local runtime's `RunJobs` as the event-loop microtask checkpoint hook.
- Exposed `queueMicrotask(callback)` using the runtime's Promise reaction queue. This keeps Promise reactions and queued microtasks in one FIFO job queue, including nested microtasks.
- Installed the binding for both persistent parser sessions and ordinary document-script execution.
- The event loop explicitly drains runtime jobs at the checkpoint and after each host microtask callback.
- Added colocated coverage in `page_pipeline_test.go` for script/task ordering, Promise reactions, `queueMicrotask`, nested microtasks, and invalid callbacks.

## Boundaries

- Promise jobs are drained synchronously when the local runtime returns from a top-level script and again at the event-loop checkpoint. There is not yet a general wait/pump for host asynchronous operations.
- The local runtime's async-job notifier is not yet connected to a blocking navigation event-loop pump. That is a separate follow-up to avoid running JS from notifier/worker goroutines.
- Promise rejection tracking/reporting remains a follow-up; rejected promises are not yet surfaced as browser console events.

## Validation

- [x] Use the repository-local JavaScript engine without adding external Goja module dependencies.
- [x] Drain Promise and nested `queueMicrotask` jobs before the next event-loop task.
- [x] Reject non-callable `queueMicrotask` arguments.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; repair any failures.
