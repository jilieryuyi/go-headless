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
- [x] Clarify that post-navigation Runtime work cannot be autonomously executed without a persistent owner; do not add a background RunJobs goroutine.

## Design constraints

1. The notifier may be called from any goroutine and must never call `RunJobs`, execute JavaScript, or mutate navigation state.
2. The wake channel is a hint, not a count of jobs. Signals may be coalesced; the owner must drain the runtime queue to quiescence.
3. The navigation goroutine is the sole owner of the Runtime and event-loop task queues.
4. Waiting must always select on the navigation context so cancellation and superseding navigation can interrupt it.
5. Do not turn ordinary synchronous script execution into an unbounded wait. Only explicit host-async suspension points may block.
6. Keep event-loop and navigation regression tests colocated in `page_pipeline_test.go`; extend existing runtime ownership tests for JS-runtime internals rather than creating one-file-per-case tests.

## Lifecycle finding

The current navigation event loop is created inside script preparation; after navigation commits, `Page` retains the Runtime and DOM bridge, while `Page.Eval` serializes access with `jsMu` and executes on its caller goroutine. There is no persistent page-owned event-loop pump after `Navigate` returns. The notifier's closure keeps the loop reachable, but it does not create an execution owner.

Therefore, adding a background goroutine that calls `RunJobs` would violate the current ownership contract, and blocking navigation on an arbitrary Promise would be incorrect. Autonomous post-navigation callbacks require an explicit persistent Runtime-owner/actor design, or a caller-driven API with documented pumping semantics.

## Next implementation slice

First define the page Runtime ownership boundary across navigation commit, `Page.Eval`, and navigation replacement. Choose either a dedicated page-owned Runtime actor or a strictly caller-driven pump; preserve serialized DOM notifications and cancellation. Only then connect wake signals to actual JS execution. Do not introduce a background goroutine that directly touches the current Runtime.
