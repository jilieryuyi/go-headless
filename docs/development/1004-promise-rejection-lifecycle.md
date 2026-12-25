# Stage 1004 — Promise rejection lifecycle tracking

## Goal

Track the ECMAScript host Promise rejection lifecycle without reporting a rejection that receives a handler before the end of the current microtask checkpoint. Preserve a later Handle notification when a previously reported rejection gains a handler.

## Implementation

- Install the Runtime's native Promise rejection tracker when browser event-loop bindings are installed.
- Keep rejected promises pending until the event-loop microtask checkpoint has drained Runtime jobs.
- A Reject followed by Handle before the checkpoint flush removes the pending rejection and is not reported as unhandled.
- A rejection still pending at checkpoint completion is recorded in unhandledPromiseRejections.
- A Handle received after a rejection has been reported is recorded in handledPromiseRejections.
- Bound retained unhandled/handled event diagnostics to 100 entries each, sharing the event-loop diagnostic overflow counter.
- Keep related tests in page_pipeline_test.go.

## Current boundaries

- Lifecycle notifications are dispatched through the public Window EventTarget as PromiseRejectionEvent instances inheriting from Event.
- The event path applies ordinary Event dispatch state, target/currentTarget/phase handling, cancellation, and post-dispatch state reset.
- Rejection records preserve the original goja.Value reason and Promise identity while the owning Runtime is alive; regression coverage verifies object identity.
- Pending and retained rejection diagnostics are bounded to 100 records. Overflow is counted and omitted records do not later generate misleading handled events.
- The event-loop checkpoint currently runs at script/navigation boundaries; a persistent post-navigation Runtime owner remains a separate Stage 1003 dependency.
- Optional host reporting is available through `WithUnhandledPromiseRejectionHandler`; `preventDefault()` suppresses the host callback, and callback panics are isolated into bounded diagnostics.

## Validation

- [x] Same-checkpoint Reject/Handle pair is not reported as unhandled.
- [x] Rejection without a handler is reported after checkpoint completion.
- [x] A handler attached after reporting creates a handled-later lifecycle record.
- [x] Preserve the original JavaScript rejection reason value and Promise identity.
- [x] Bound pending and retained rejection diagnostics and test overflow.
- [x] Expose lifecycle records through the public window EventTarget using PromiseRejectionEvent instances.
- [x] Verify event prototype identity, dispatch target/phase, post-dispatch state reset, and cancellation.
- [x] Add configurable host reporting for uncanceled `unhandledrejection` events and honor `preventDefault()`.
- [ ] Run focused/full Go tests, race detector, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.

## CI checkpoint — 2026-12-21

The latest observed main documentation checkpoint is e64cd4c80443001a69385261d1b214423aa1928a; Actions run https://github.com/jilieryuyi/go-headless/actions/runs/50753549480 was queued on Ubuntu, macOS, and Windows when checked. These results remain pending, not passing.
## Increment — pending rejection queue reference release (2026-12-21)

- [x] Replace append-based removal from `pendingPromiseRejectionOrder` with in-place compaction.
- [x] Clear the vacated tail slot so a Promise handled before checkpoint completion is not retained by the slice backing array.
- [x] Add a regression test that captures the backing array and verifies the removed Promise slot is nil.
- [x] Keep the regression in the existing `page_pipeline_test.go`.
- [ ] Run focused and full Go tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.

Commits: source `112ac4d273de16bf21252c5a084af64473eae795`; regression test `b8f6bc00aebdcef28d09c1df9103edb8c60f8a6c`.

## Increment — configurable host reporting and cancellation policy (2026-12-21)

- [x] Add `WithUnhandledPromiseRejectionHandler(func(reason any))` as a browser option; nil handlers are rejected.
- [x] Inherit the configured handler into each new Page and its parser Runtime session.
- [x] Dispatch the page's `unhandledrejection` event before host reporting.
- [x] Honor `preventDefault()`: canceled events suppress the host callback; uncanceled events invoke it with the original rejection reason exported to Go.
- [x] Keep page event delivery independent from host reporting; the event remains observable even when canceled.
- [x] Isolate host callback panics and retain them in bounded Runtime diagnostics rather than aborting the event-loop checkpoint.
- [x] Add tests for cancellation, default host reporting, option validation, and Browser-to-Page option inheritance in the existing `page_pipeline_test.go`.
- [ ] Run focused/full tests, race detector, vet, and verify CI across Ubuntu/macOS/Windows.

API note: no host callback is installed by default, so existing applications retain their previous behavior unless they opt in.


### Verification checkpoint

- Code commits: `c95db71` (Browser option), `a3920e8` (Page inheritance), `268fa2e` (dispatch cancellation and callback isolation), `5fe71c1` (regression tests).
- Documentation commit: `ea7f0b8`.
- Exact latest code-bearing commit CI runs: [50756976782](https://github.com/jilieryuyi/go-headless/actions/runs/50756976782) (test commit `5fe71c1`).
- Latest inspected job state: Ubuntu, macOS, and Windows are all queued with no runner assigned. No passing or failing result is available yet; validation remains pending.


## Increment — Runtime shutdown cleanup (2026-12-21)

- [x] Add an owner-thread event-loop close operation.
- [x] Clear task and microtask queues, Runtime callbacks, error diagnostics, Promise tracking maps/order slices, retained lifecycle records, and host dispatch callbacks.
- [x] Invoke cleanup from the Page Runtime owner's cleanup hook after closing the DOM bridge.
- [x] Reject new task and microtask enqueue attempts after close.
- [x] Add a regression test in `page_pipeline_test.go` covering retained-state release and closed-queue behavior.
- [ ] Run focused/full tests, race detector, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.

Code commits: `a9136c4` (shutdown cleanup), `be7a2e5` (regression test).

## Source audit follow-up — duplicate close declaration (2026-12-21)

- [x] Removed a stale duplicate `browserEventLoop.close` method that only marked the loop closed and conflicted with the later cleanup implementation at compile time.
- [x] Retained the cleanup implementation that clears task/microtask queues, Promise tracking state, and host callbacks; `TestBrowserEventLoopCloseReleasesRetainedRuntimeState` already asserts this contract.
- [ ] Verify focused/full Go tests, race, vet, CGO-disabled builds, and exact-head Ubuntu/macOS/Windows CI.

Commit: `a556b52210b4099683397b8be347790d16d80872`.

## Increment — Host rejection callback panic isolation regression (2026-12-21)

- [x] Added `TestParserScriptSessionIsolatesUnhandledPromiseHandlerPanic` to the existing `page_pipeline_test.go`.
- [x] The regression rejects a Promise with a configured host callback that panics, then asserts the Runtime Owner request completes, the unhandled rejection is retained, and the recovered panic is recorded in bounded event-loop diagnostics.
- [ ] Focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI remain pending.

Commit: `5d7d3a8580059d06a635e3394f66530ccf3548b5`.

## Increment — Bounded host callback panic diagnostics (2026-12-21)

- [x] Added `TestParserScriptSessionBoundsUnhandledPromiseHandlerPanicDiagnostics` beside the existing Promise lifecycle tests in `page_pipeline_test.go`.
- [x] Exercises repeated callback panics with an almost-full diagnostics buffer; verifies retained diagnostics never exceed `maxReportedMicrotaskErrors` and overflow increments `droppedReportedErrors`.
- [ ] Focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI remain pending.

Commit: `aceded85fbfe4f929d2386d5f855d7c18aaaa085`.
