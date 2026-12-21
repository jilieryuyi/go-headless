# Stage 1002 — Promise and queueMicrotask checkpoint integration

## Goal

Connect the repository-local JavaScript runtime's Promise job queue to the navigation-owned event-loop turn, and expose browser-style `queueMicrotask` with the same FIFO semantics.

## Implementation

- Corrected the runtime import to use the repository-local `js` package. The project intentionally removed the external `github.com/dop251/goja` module in Stage 997-era dependency cleanup; the navigation script layer must not reintroduce it.
- Added `installBrowserEventLoopBindings`, which registers the local runtime's `RunJobs` as the event-loop microtask checkpoint hook and wires `SetJobQueueNotifier` to a navigation-owned wake signal.
- Added a coalescing, buffered wake channel and a context-aware wait primitive. The notifier is safe to invoke from arbitrary host goroutines and never executes JavaScript inline.
- Initially exposed `queueMicrotask(callback)` using Promise reactions; this was later found to have incorrect exception semantics and was replaced in Stage 1005 by native jobs enqueued into the same FIFO ECMAScript job queue.
- Installed the binding for both persistent parser sessions and ordinary document-script execution.
- The event loop explicitly drains runtime jobs at the checkpoint and after each host microtask callback.
- Added colocated coverage in `page_pipeline_test.go` for script/task ordering, Promise reactions, `queueMicrotask`, nested microtasks, and invalid callbacks.

## Boundaries

- Promise jobs are drained synchronously when the local runtime returns from a top-level script and again at the event-loop checkpoint. There is not yet a general wait/pump for host asynchronous operations.
- The wake signal is connected, but the blocking navigation pump does not yet wait on it. The next stage must integrate waiting only at points where navigation is allowed to suspend, then drain `RunJobs` on the navigation owner goroutine.
- Promise rejection tracking/reporting remains a follow-up; rejected promises are not yet surfaced as browser events.
- Native `queueMicrotask` callback exceptions are captured separately from Promise rejections. Delivery to a public page error/event surface remains pending in Stage 1005.

## Validation

- [x] Use the repository-local JavaScript engine without adding external Goja module dependencies.
- [x] Drain Promise and nested `queueMicrotask` jobs before the next event-loop task.
- [x] Reject non-callable `queueMicrotask` arguments.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; repair any failures.
- [x] Connect the runtime async-job notifier to a thread-safe, coalescing navigation wake signal.
- [ ] Integrate the wake signal into a real navigation wait/pump and verify cancellation/shutdown races.
