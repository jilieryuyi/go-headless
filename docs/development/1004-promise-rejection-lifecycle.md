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
- Configurable host-console reporting for uncanceled unhandledrejection events is not implemented.

## Validation

- [x] Same-checkpoint Reject/Handle pair is not reported as unhandled.
- [x] Rejection without a handler is reported after checkpoint completion.
- [x] A handler attached after reporting creates a handled-later lifecycle record.
- [x] Preserve the original JavaScript rejection reason value and Promise identity.
- [x] Bound pending and retained rejection diagnostics and test overflow.
- [x] Expose lifecycle records through the public window EventTarget using PromiseRejectionEvent instances.
- [x] Verify event prototype identity, dispatch target/phase, post-dispatch state reset, and cancellation.
- [ ] Add configurable host-console reporting for uncanceled unhandledrejection events.
- [ ] Run focused/full Go tests, race detector, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.

## CI checkpoint — 2026-12-21

The latest observed main documentation checkpoint is e64cd4c80443001a69385261d1b214423aa1928a; Actions run https://github.com/jilieryuyi/go-headless/actions/runs/50753549480 was queued on Ubuntu, macOS, and Windows when checked. These results remain pending, not passing.