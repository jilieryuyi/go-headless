# Stage 1006 — Page Runtime owner actor design

## Goal

Give every active Page JavaScript realm one persistent goroutine owner so post-navigation host completions can resume Promise jobs without executing JavaScript on arbitrary worker goroutines. This is a design milestone; it intentionally does not add an unsafe background `RunJobs` call to the current Runtime.

## Current ownership problem

- Navigation currently creates the Runtime and DOM bridge on the navigation caller goroutine.
- Parser-blocking scripts and their microtask checkpoints execute on that navigation goroutine.
- Navigation commit stores the Runtime and bridge on Page.
- `Page.Eval` later acquires `Page.jsMu` and executes on whichever goroutine called Eval.
- `Runtime.SetJobQueueNotifier` can signal from a worker, but a signal alone cannot safely execute Runtime jobs after Navigate returns.
- Therefore the current design has serialized access, but no stable goroutine owner across the Page lifetime.

## Target ownership model

A Page-owned `pageRuntimeOwner` goroutine is the sole owner of one Runtime and its DOM bridge. It is responsible for:

1. Creating and initializing the Runtime and bridge.
2. Executing parser scripts, Page.Eval requests, and host-triggered JS callbacks.
3. Draining Promise jobs, native `queueMicrotask` jobs, and asynchronous Runtime completions.
4. Applying document/realm replacement and shutting down the Runtime.
5. Exporting JS results before returning them to callers; no Runtime-bound `Value`, `Object`, or `Promise` may escape the owner.

Callers submit typed requests and receive results through buffered response channels. Request execution and Runtime access are serialized by the owner, not by a mutex around calls from arbitrary goroutines.

## Actor wake and scheduling contract

- Runtime job-queue notifier callbacks remain signal-only and may run on any goroutine.
- The owner selects between API requests, a coalesced async-job wake channel, and owner shutdown.
- On a wake, the owner drains Runtime jobs to quiescence, then finalizes the microtask checkpoint and rejection lifecycle records.
- The notifier never executes JavaScript, mutates Page state, or blocks waiting for the owner.
- Ordinary navigation/Eval must not wait indefinitely for unresolved Promises. Only explicit host-async operations or caller-requested waits may suspend.
- Queue fairness must prevent an infinite microtask chain from starving API requests; preserve a bounded checkpoint policy and return control to the owner select loop at defined limits.

## Navigation and realm generation

- Each navigation candidate receives a monotonically increasing generation.
- A candidate Runtime owner is initialized and used for candidate parser scripts before commit; it is not published as the active Page owner until the navigation commit succeeds.
- Commit atomically swaps the active owner/document/generation. The previous owner is cancelled and closed after the swap, outside Page navigation locks.
- A failed or superseded candidate closes its owner and never replaces the active Page realm.
- Every request carries the expected generation. Stale requests fail deterministically instead of executing against a replacement document.
- Async completions capture the generation that created them; stale completions are discarded or settled according to the host API contract, never applied to a newer realm.

## Reentrancy, callbacks, and lock ordering

- Do not invoke user callbacks while holding Page navigation/state locks.
- Do not synchronously submit a request to the same owner from a host callback already executing on that owner; this would deadlock. Host callbacks must either operate directly on owner-owned state or enqueue a later owner task.
- Page notifications (`OnChange`, `OnLoad`, request callbacks) are dispatched outside the owner and Page locks, using immutable snapshots or exported values.
- Define one lock order for Page metadata and owner publication. The preferred approach is to avoid holding `navMu` or `jsMu` while waiting on owner responses.
- Cancellation interrupts active script execution and is observed by queued requests before they start.

## Compatibility and API migration

- Preserve the synchronous `Page.Eval(ctx, source)` signature by implementing it as a request/response round trip to the owner.
- Preserve result export semantics: export while still on the owner goroutine.
- Keep `ScriptExecutor` execution on the owner goroutine. Its `ScriptExecution.Runtime` field is only valid during the callback and must not be retained or used asynchronously; document and test this contract.
- Introduce the owner behind internal interfaces first. Avoid exposing raw Runtime pointers through new public Page APIs.
- Keep DOM bridge mutation and notification ordering equivalent to the current parser pipeline.

## Incremental implementation plan

- [x] 1006.1 Define internal request/result types, owner lifecycle, coalesced wake channel, and a Runtime factory seam (Runtime creation occurs inside the owner goroutine).
- [x] 1006.2 Implement a minimal owner goroutine that serializes Runtime requests and drains asynchronous Runtime jobs after notifier wakeups.
- [x] 1006.3 Add colocated tests for serialized request ordering, async job wake/drain, pre-dispatch cancellation, and close behavior.
- [x] Interrupt active JavaScript requests when their context is cancelled and verify the Runtime remains reusable.
- [x] Bind owners to non-zero navigation generations and reject mismatched requests before Runtime execution.
- [x] Interrupt active scripts when the owner context is cancelled or the owner is closed; wait for Runtime shutdown.
- [x] Publish/swap candidate owners atomically with the document and generation; reject stale owner requests.
- [ ] Add explicit stale asynchronous host-completion rejection and public async checkpoint/rejection lifecycle integration.
- [x] 1006.4 Move parser script execution and DOM bridge initialization into the candidate owner without changing navigation commit semantics.
- [x] 1006.5 Publish/swap the candidate owner at commit and close superseded owners safely.
- [x] 1006.6 Route Page.Eval through the active owner; export values before returning.
- [x] Run the browser microtask checkpoint and flush bounded Promise rejection diagnostics on persistent owner wakeups.
- [x] Verify a queued `queueMicrotask` DOM mutation runs after `Page.Eval` returns and dispatches `OnChange` outside the owner.
- [ ] 1006.7 Finish stale host-completion handling and public `unhandledrejection`/`rejectionhandled` event integration.
- [ ] 1006.8 Add race, shutdown, navigation replacement, callback reentrancy, and cross-platform CI coverage.

## Progress

- Added internal `pageRuntimeOwner` in `runtime_owner.go`. It creates the Runtime on its own goroutine, serializes request callbacks, and installs a signal-only notifier that wakes the owner to call `RunJobs`.
- Parser sessions now initialize the DOM bridge and browser event loop on the candidate owner. Parser-blocking, async, and deferred classic scripts execute through owner requests; `ScriptExecution.Runtime` is only passed to the executor during the owner callback.
- Navigation commit publishes the candidate owner and its generation with the document, then closes the previous owner outside Page locks. Failed candidates close their unpublished owner.
- `Page.Eval` now submits a generation-bound request and exports the result on the owner goroutine. Candidate script diagnostics omit Runtime pointers.
- `Page.Close` cancels navigation and closes the active owner. `Browser` tracks pages, closes them during `Browser.Close`, rejects new pages after shutdown, and removes individually closed pages from its registry.
- Added colocated tests for owner publication, navigation replacement/old-owner shutdown, Browser shutdown cleanup, owner-wakeup Promise rejection flushing, post-Eval `queueMicrotask` execution, and interruption of an active async checkpoint during owner close.
- `Page.Eval` now captures/restores its DOM mutation hook inside the owner request. Dispatched requests wait for owner-side interruption/cleanup before returning cancellation, preventing caller/owner races over document hooks.
- Candidate DOM mutations are buffered atomically until commit; the commit handoff cannot lose mutations racing with an asynchronous owner wake. Owner-triggered `OnChange` callbacks are dispatched outside the owner, while direct Go DOM mutations and `Page.Eval` notifications remain synchronous.
- Owner wakeups now run the browser microtask checkpoint, including bounded Promise rejection diagnostic flushing. Post-Navigate asynchronous Page completion tests and public `unhandledrejection`/`rejectionhandled` event dispatch remain incomplete; do not claim those public events are implemented.
- DOM change notifications caused by owner wakeups are dispatched outside the owner so callbacks can safely call Page APIs. A colocated reentrancy test covers `OnChange` calling `Page.Eval`.

## Acceptance criteria

- No JavaScript Runtime method is called from a goroutine other than its owner.
- Runtime creation, bridge installation, script execution, job draining, result export, and close all occur on the same owner goroutine.
- Navigation replacement cannot deliver stale completions to the new document.
- Page.Eval remains synchronous from the caller's perspective and preserves context cancellation.
- Async jobs can wake and execute after Navigate returns, without a background goroutine bypassing the owner.
- Existing parser ordering, DOM notifications, and public API behavior remain covered by regression tests.

## Constraints

- Keep Page/pipeline regression tests colocated in `page_pipeline_test.go`; keep Runtime-owner internals in one focused `js/runtime_ownership_test.go` file where possible.
- Do not add a public `Page.Pump` until a stable owner contract exists.
- Do not implement an actor by wrapping the existing caller-owned Runtime with a goroutine after it has already been used; Runtime creation itself must happen inside the owner.
- Do not claim autonomous post-navigation Promise execution until Stage 1006.7 is implemented and tested.
