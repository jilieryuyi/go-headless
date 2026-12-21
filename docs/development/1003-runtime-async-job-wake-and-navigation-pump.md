# Stage 1003 — Runtime async-job wake and navigation pump

## Goal

Allow host asynchronous completions to wake a navigation-owned JavaScript event loop without ever executing JavaScript from a worker/notifier goroutine.

## Current status

- [x] Connect the local runtime's `SetJobQueueNotifier` to a buffered, coalescing event-loop wake channel.
- [x] Keep notifier callbacks signal-only; JavaScript remains owned by the navigation goroutine.
- [x] Add context-aware waiting for a runtime-job notification and verify cancellation is propagated.
- [x] Add focused tests for cross-goroutine wakeup and coalesced notifications.
- [x] Verify a real asynchronous producer (`Atomics.waitAsync` timeout) notifies the host and resolves its Promise when the owner drains Runtime jobs.
- [x] Verify the browser event-loop checkpoint drains the real `Atomics.waitAsync` completion after consuming the wake signal.
- [ ] Integrate waiting into navigation only at explicit asynchronous suspension points. The current pipeline remains synchronous and must not block merely because a page has a pending Promise.
- [ ] After wakeup, drain runtime jobs on the navigation owner goroutine and perform a complete microtask checkpoint.
- [ ] Verify navigation replacement, caller cancellation, timeout, and shutdown races.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and Ubuntu/macOS/Windows CI.

## Design constraints

1. The notifier may be called from any goroutine and must never call `RunJobs`, execute JavaScript, or mutate navigation state.
2. The wake channel is a hint, not a count of jobs. Signals may be coalesced; the owner must drain the runtime queue to quiescence.
3. The navigation goroutine is the sole owner of the Runtime and event-loop task queues.
4. Waiting must always select on the navigation context so cancellation and superseding navigation can interrupt it.
5. Do not turn ordinary synchronous script execution into an unbounded wait. Only explicit host-async suspension points may block.
6. Keep event-loop and navigation regression tests colocated in `page_pipeline_test.go`; extend existing runtime ownership tests for JS-runtime internals rather than creating one-file-per-case tests.

## Next implementation slice

Trace actual runtime async-job producers and their lifecycle. Then identify the navigation operation that owns each pending completion and add a bounded wait/drain boundary there. Do not expose a generic blocking loop until a real producer and completion contract are connected.
