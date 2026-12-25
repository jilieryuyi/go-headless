# Stage 1006 — Page Runtime owner actor design

## Goal

Give every active Page JavaScript realm one persistent goroutine owner so parser scripts, `Page.Eval`, and post-navigation asynchronous jobs execute on a single Runtime-owning goroutine. The initial design is now integrated through Stage 1006.6; remaining work focuses on end-to-end async host completions, public rejection events, and lifecycle hardening.

## Pre-integration ownership problem

- Before Stage 1006 integration, navigation created the Runtime and DOM bridge on the navigation caller goroutine.
- Parser-blocking scripts and their microtask checkpoints executed on that navigation goroutine.
- Navigation commit stored the Runtime and bridge on Page.
- `Page.Eval` later executed on whichever goroutine called Eval, guarded only by `Page.jsMu`.
- A job-queue notifier could signal from a worker, but there was no persistent owner to safely execute Runtime jobs after Navigate returned.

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
- [ ] 1006.7 Finish production host-completion adapters and uncanceled rejection default reporting; public rejection event dispatch and shared light-DOM EventTarget foundations are implemented.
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
- Owner wakeups run the browser microtask checkpoint and rejection lifecycle dispatch. Public `unhandledrejection`/`rejectionhandled` events now use `PromiseRejectionEvent` and the shared EventTarget dispatch path; post-Navigate host-operation completion integration and default host-console reporting remain incomplete.
- DOM change notifications caused by owner wakeups are dispatched outside the owner so callbacks can safely call Page APIs. A colocated reentrancy test covers `OnChange` calling `Page.Eval`.

### 1006.7a implementation progress (2026-12-21)

- Added `pageRuntimeHostCompletion` and a capacity-64 completion queue to `runtime_owner.go`.
- Host producers enqueue without waiting for JavaScript execution; owner wakeups remain coalesced.
- Completion callbacks and their microtask checkpoint execute only on the owning goroutine, with a bounded execution context and interruption on shutdown.
- Duplicate non-zero completion IDs are ignored within a bounded 256-ID rolling window; IDs must be monotonically increasing per owner. Invalid IDs, stale generations, queue saturation, and closed owners return explicit errors.
- Regression coverage is colocated in `page_pipeline_test.go`. The queue is currently an internal foundation: concrete network/timer/host-operation producers have not yet been migrated to it. Completion IDs are monotonic per owner and deduplicated in a bounded 256-ID rolling window; completions older than that window are discarded as stale.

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

## Stage 1006.7 — stale host completions and rejection lifecycle (next implementation)

**Status: in progress.** The first owner-bound completion queue and focused regression tests are committed; production host-operation adapters still need integration/review. Do not count Stage 1006.7 as complete.

### 1006.7a — owner-bound host completion envelope
- [x] Define a host completion envelope containing the originating navigation generation, completion ID/kind, and host-owned Go data/error; document that Goja Runtime values must never cross goroutines.
- [x] Add a bounded (64-entry), non-blocking owner enqueue path, coalesced wakeups, and deterministic rejection after owner shutdown.
- [x] Validate the captured generation both when accepting and immediately before applying a completion; check shutdown again before execution.
- [x] Specify stale completion behavior: discard against a replaced/closed realm; completion execution remains bound to the originating owner.
- [x] Add colocated tests for successful completion before close, rejection after close, stale generation, duplicate delivery, queue saturation, and shutdown interruption during completion. Add production adapter/cancellation integration tests with the host APIs.

### 1006.7b — Promise rejection event lifecycle
- [x] Reuse the Runtime rejection tracker as the sole source of reject/handle transitions.
- [x] Keep rejection records owner-confined and keyed by Promise identity; do not expose Promise pointers outside the owner.
- [x] Queue unhandledrejection only after the relevant microtask checkpoint and suppress it if the Promise is handled before dispatch.
- [x] Queue rejectionhandled when a previously reported rejection becomes handled.
- [x] Dispatch events through the shared page EventTarget model as cancelable `PromiseRejectionEvent` instances; keep diagnostic logging distinct from public event dispatch.
- [ ] Implement host default reporting for uncanceled `unhandledrejection` events.
- [x] Add colocated tests for same-checkpoint handling, late handling, duplicate tracker notifications, and event-handler reentrancy.
- [ ] Add host-completion integration and navigation-replacement tests for public rejection event delivery.

### 1006.8 — lifecycle and concurrency acceptance
- [ ] Exercise race detection across concurrent Eval, owner wakeups, navigation replacement, Page.Close, and Browser.Close.
- [ ] Verify callbacks can call Page APIs without owner or navigation-lock reentrancy deadlocks.
- [ ] Verify shutdown interrupts an active checkpoint and waits for the owner to release Runtime state.
- [ ] Run focused tests, CGO_ENABLED=0 go test ./..., go test -race ./..., CGO_ENABLED=0 go vet ./..., and exact-head Ubuntu/macOS/Windows Actions.
- [ ] Record each platform result against the exact commit; queued jobs remain pending and failures are fixed without abandoning later independent work.

### Working boundary
The implementation provides the Runtime owner, parser/Eval routing, wake-driven microtask checkpoints, bounded rejection tracking, public PromiseRejectionEvent dispatch, and shared Window/Document/Element EventTarget behavior with light-DOM capture/target/bubble propagation. General host-operation Promise completion adapters and uncanceled rejection default reporting remain outstanding; generation/shutdown checks must remain enforced when adapters are connected.


### 1006.7a concurrency follow-up (2026-12-21)

- [x] Add a concurrent-producer regression in the existing `page_pipeline_test.go`: 32 goroutines submit the same stable completion ID while the owner is occupied by an API request.
- [x] Verify concurrent enqueue remains non-blocking and that duplicate deliveries are applied exactly once after the owner resumes.
- [x] Keep the test in the existing page pipeline suite; no additional test file.
- [ ] Run the focused owner/completion tests, full CGO-disabled suite, race detector, and vet.
- [ ] Verify exact-head Ubuntu/macOS/Windows Actions; all queued results remain pending until GitHub reports a conclusion.

Test commits: `de3a351fc51304d30bc76cef13caedf709dd5461`, `0d2b02853748d30ce00b821dd5e64dce0e2447fc`.


### 1006.7b follow-up — idempotent rejection tracking (2026-12-21)

- [x] Make repeated `PromiseRejectionReject` tracker notifications idempotent while a Promise is pending or after it has already been reported.
- [x] Preserve the original pending/reported reason and avoid creating duplicate unhandled-rejection records from repeated notifications.
- [x] Add `TestBrowserEventLoopIgnoresDuplicatePromiseRejectionNotifications` to the existing `page_pipeline_test.go`; cover duplicate notification before and after checkpoint reporting.
- [ ] Run focused rejection lifecycle tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI. Latest head `a191ff20edd7d5534ac641e50cae8101b163e0c2` has Actions queued; queued is not a passing result.
- [ ] Continue with public event dispatch only after confirming the page event-target model and cancelable/default-reporting semantics.

Implementation commit: `20987a20f1d5744f602e5fa5a461c2755ea1d958`.
Regression test commit: `a191ff20edd7d5534ac641e50cae8101b163e0c2`.


### 1006.7b follow-up — suppress late duplicate reject after handling (2026-12-21)

- [x] Retain a bounded owner-confined set of Promises already observed as handled.
- [x] Ignore a delayed duplicate reject notification for a Promise whose rejection was already handled, preventing an unhandled record from being resurrected.
- [x] Extend the existing duplicate-notification regression to cover reject-after-handle ordering and ensure only one handled record is retained.
- [ ] Run focused tests, full CGO-disabled suite, race detector, and vet.
- [ ] Verify exact-head CI and record platform conclusions; latest Actions runs remain pending until GitHub reports completion.

Implementation commit: `257c91dd5019ed7591a40de9d6cf732b69136981`.
Regression test commit: `0cc4b298247a5d97bb589d38e74d87e956606e9d`.


### 1006.7b follow-up — dispatch Promise rejection events to window (2026-12-21)

- [x] Expose the underlying JavaScript Promise value from the Goja Promise wrapper for host event payloads.
- [x] Dispatch `unhandledrejection` and `rejectionhandled` from the page Runtime owner to `window.addEventListener` listeners and `window.onunhandledrejection` / `window.onrejectionhandled` handlers.
- [x] Provide event `type`, `promise`, `reason`, `cancelable`, `preventDefault()`, and observable `defaultPrevented`.
- [x] Publish the reported-Promise state before invoking `unhandledrejection` script, so attaching a handler inside that event can produce the matching handled transition.
- [x] Add regression coverage in `page_pipeline_test.go` for event payload identity, listener/property handlers, preventDefault, and handling during dispatch.
- [ ] Expand shared EventTarget behavior and define host default reporting/cancellation semantics; current support is limited to window listeners for these two rejection event types, and preventDefault is observable but does not yet suppress a host console report.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and verify exact-head multi-platform CI.

Implementation commits: `807e20f04d6474267919421d8323cd315b899650`, `3e8dad581760952655216c835f55e79cc2c4daa5`, `850a3dbd974bceacb2391efb87ca571a7d39d294`, `c376208bc36b37fa711bb981504555930c2683d4`.
Regression test commits: `79bedbff0dae025d823c9dcdc22ed37141dca36d`, `a1f91e1866d8b38f4aee38fff7302649219457f2`.


### 1006.7b follow-up — deterministic rejection event checkpoint queue (2026-12-21)

- [x] Preserve Promise rejection tracker order instead of ranging over a map when dispatching `unhandledrejection`.
- [x] Queue `rejectionhandled` transitions from the Promise tracker and dispatch them during the event-loop checkpoint, rather than re-entering page script directly from the tracker callback.
- [x] Detach queue snapshots before dispatch so events enqueued by an event listener are retained for the next checkpoint instead of being lost.
- [x] Remove handled-before-report Promises from the pending order queue to keep retained queue state bounded.
- [x] Add tests for tracker-order delivery, deferred `rejectionhandled`, and a listener that creates another rejected Promise during dispatch.
- [ ] Run focused tests, full CGO-disabled suite, race detector, and vet.
- [ ] Verify exact-head CI. The current Actions environment has shown queued runs for earlier heads; no successful result is claimed for this update.

Implementation commits: `b0c7c3590bab22c7de7da648d5048115b67900c9`, `5ffdb00901b5449f89d9a769101bf15c32fb9380`.
Regression test commits: `4475ecc5df53bf954c1f1da9c75ffe0abc9a80ee`, `7cafa5046274976493b326329e7881c517f679bf`.


### 1006.7b follow-up — EventTarget listener compatibility (2026-12-21)

- [x] Add `target`, `currentTarget`, `eventPhase`, and `isTrusted` fields to Promise rejection event objects.
- [x] Support both function listeners and EventListener objects with callable `handleEvent`; object callbacks receive the listener object as `this`.
- [x] Retain duplicate-registration suppression and listener removal behavior for the window rejection event target.
- [x] Add regression coverage for duplicate registration, removal, object listeners, callback `this`, and event target identity in `page_pipeline_test.go`.
- [ ] Generalize the implementation into shared Window/Document/Element EventTarget infrastructure; current support remains window-only for Promise rejection events.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and confirm exact-head CI.

Implementation commit: `b2d3ae719574940bff79d092c668d733be289012`.
Regression test commit: `bd0a16d374bde7a8af5dae95abbe131bbe3439cd`.


### 1006.7b test harness correction (2026-12-21)

- [x] Install the browser event-loop bindings in each newly added DOM rejection-event test so Goja's Promise rejection tracker is actually connected; DOM bridge installation alone does not install the Promise tracker.
- [x] Keep the tests in `page_pipeline_test.go`.
- [ ] Confirm the corrected tests by exact-head CI and local test execution when available.

Test correction commit: `1dc8146f9ac72e89748ae081dd86141dff0f4c03`.


### 1006.7b follow-up — complete EventListener object registration (2026-12-21)

- [x] Accept object listeners with callable `handleEvent` during `window.addEventListener` registration, matching the dispatch path already implemented.
- [x] Ensure every Promise rejection DOM test installs `installBrowserEventLoopBindings`; the DOM bridge alone does not register Goja's Promise rejection tracker.
- [ ] Verify compilation and test behavior on the exact current head through local tests and GitHub Actions; queued CI is not considered passed.

Implementation commit: `cd89faef135cd5112251de7451f45587c97a943a`.
Test harness correction commit: `1dc8146f9ac72e89748ae081dd86141dff0f4c03`.


### 1006.7b follow-up — listener removal during dispatch (2026-12-21)

- [x] Re-check listener registration before each snapshot callback so a listener removed by an earlier callback is skipped in the current dispatch.
- [x] Add a regression test proving removal during `unhandledrejection` dispatch prevents the removed callback from running.
- [ ] Run local focused/full/race/vet validation and confirm exact-head CI.

Implementation commit: `cc6f7f057749c6afd568349a0e86e9134e115d6e`.
Regression test commit: `85c5f8f95cbce2e7a507ecf8fd999254f1fa9c30`.


### 1006.7c — shared DOM EventTarget foundation (2026-12-21)

- [x] Replace the Window-only listener registry with a registry keyed by the JavaScript EventTarget object.
- [x] Extract common `addEventListener` / `removeEventListener` behavior, including function and `handleEvent` object listeners, duplicate suppression, and removal.
- [x] Install the shared listener API on Window, Document, and Element objects.
- [x] Add a common listener dispatch path with listener-removal checks and exception isolation.
- [x] Expose a basic `dispatchEvent` path that sets target/currentTarget/eventPhase and returns false when a cancelable event has been prevented.
- [x] Route Promise rejection events through the shared Window listener dispatcher while preserving their event-specific fields and `onunhandledrejection` / `onrejectionhandled` properties.
- [x] Add focused tests for Window/Document/Element registration, dispatch, listener receiver, cancellation return value, and exception isolation in `page_pipeline_test.go`.
- [x] Add standards-compatible Event object construction and readonly event state.
- [ ] Add capture/options support, once/passive/signal semantics, and capture/target/bubble propagation across the DOM tree.
- [ ] Decide and implement host default reporting semantics for canceled Promise rejection events.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and verify exact-head CI.

Implementation commit: `8af1fa056bc1d211eddd12adfff48717dc94ab30`.
Regression test commits: `0b02088b7fc7bdd6c72e0b07079f794358a8197f`, `873165fefb121c23e84f993ce34b34c72292ce04`.


### 1006.7c follow-up — shared event handler properties (2026-12-21)

- [x] Dispatch `on{type}` property handlers through the same shared EventTarget path for Window, Document, and Element.
- [x] Keep Promise rejection `onunhandledrejection` and `onrejectionhandled` handlers on that same shared path, avoiding a separate duplicate dispatch implementation.
- [x] Add Document and Element property-handler receiver/currentTarget regression coverage.
- [ ] Add handler-property IDL accessors and standard return-false cancellation behavior; current implementation reads the corresponding `on{type}` property directly at dispatch time.
- [ ] Complete options, propagation, and exact-head test/CI validation.

Implementation commit: `e9348b37fa2647cc6cb9479269275e86b868b6a5`.
Regression test commit: `7b91c843d12491cdf50103c0fe180e65ac105ed3`.


### 1006.7c follow-up — listener option identity and once (2026-12-21)

- [x] Represent listener registrations as records carrying callback identity, capture flag, and once flag.
- [x] Make duplicate suppression and removal match both callback identity and capture flag.
- [x] Accept boolean capture options and option objects with `capture` / `once`.
- [x] Remove `once` listeners before invoking them, so recursive dispatch cannot invoke them twice.
- [x] Ignore null and undefined listeners.
- [x] Add regression coverage for once semantics and capture-sensitive registration/removal in `page_pipeline_test.go`.
- [ ] Implement passive listener cancellation behavior and AbortSignal-driven listener removal.
- [ ] Implement capture/target/bubble traversal through the DOM tree; current dispatch remains target-local.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and confirm exact-head CI.

Implementation commits: `9dccfe8b6c3e6af2986109a8d85f06cb23afe3f2`, `4caee98f4a57727a703b243fafe10f6cd661e383`.
Regression test commit: `715b44ea851430e9f03b4b870a20138d1c1e81cf`.


### 1006.7c follow-up — passive listener cancellation (2026-12-21)

- [x] Parse the `passive` option on object-form listener options.
- [x] Suppress `preventDefault()` effects while a passive listener is executing.
- [x] Respect `cancelable: false` for event-like objects dispatched through the shared target.
- [x] Restore the event's original `preventDefault` method after each listener callback.
- [x] Add regression tests for passive and non-cancelable event behavior in `page_pipeline_test.go`.
- [x] Add AbortSignal-driven listener removal and detach abort hooks on abort, manual removal, and once completion (signal-like objects exposing `aborted`, `addEventListener`, and `removeEventListener`).
- [ ] Add broader target/page teardown cleanup and native AbortController/AbortSignal construction.
- [x] Add a basic `Event` constructor with readonly type/flags/target/currentTarget/eventPhase/defaultPrevented/isTrusted/timeStamp state and `preventDefault` / propagation-stop state methods; dispatch updates private state rather than writing readonly JS properties.
- [ ] Complete DOM capture/target/bubble traversal and full propagation-stop behavior.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation commit: `0957abfe155fa2388b3247a473e2264612cc4aa2`.
Regression test commit: `54286d19d28779b5d1e00edd6b9be7254a686073`.
- Follow-up robustness fixes: pass each registration's passive flag explicitly into callback dispatch and restore the prior passive state after nested dispatch (`2f63e7d35429ba043d093d5c79d3eb8af87df9f1`, `72433eee8a73de1f1b07c50a3eb9bb8743f0f712`).



### 1006.7c follow-up — AbortSignal listener lifecycle (2026-12-21)

- [x] Parse the optional `signal` member from object-form EventListenerOptions.
- [x] Skip registration when the supplied signal is already aborted.
- [x] Remove the associated EventTarget listener when the signal dispatches `abort`.
- [x] Detach the abort callback when the listener is manually removed or removed by `once`, avoiding stale signal-side references.
- [x] Reject non-object signals and signal-like objects without callable `addEventListener` / `removeEventListener`.
- [x] Add colocated coverage for abort, already-aborted signals, manual removal, and once cleanup in `page_pipeline_test.go`.
- [ ] Add native AbortController/AbortSignal constructors and full DOM Event/propagation semantics.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and verify exact-head CI.

Implementation commit: `72eccdecad0297acd81a0eeb879b29b8b733a30d`.
Regression test commit: `5aa06466d79a4774116a259ea61713e2c0a8e194`.

Compatibility boundary: this increment accepts an AbortSignal-like object supplied by the embedding environment or script. It does not add native `AbortController` / `AbortSignal` globals.


### 1006.7c follow-up — Event constructor and readonly state (2026-12-21)

- [x] Expose a constructable global `Event(type, init)` with `bubbles`, `cancelable`, and `composed` initialization.
- [x] Expose readonly event attributes for type, flags, target/currentTarget, eventPhase, defaultPrevented, isTrusted, and timeStamp.
- [x] Keep native Event state in a bridge-owned record so dispatch can update readonly fields without mutating JS properties.
- [x] Implement cancelable-aware `preventDefault()` and passive-listener suppression for constructed Events.
- [x] Add `stopPropagation()` and `stopImmediatePropagation()` state flags as groundwork for tree propagation.
- [x] Add colocated tests for initialization, readonly mutation behavior, dispatch-time state, cancellation, passive listeners, and non-cancelable Events.
- [ ] Apply stop flags during capture/target/bubble traversal; add propagation path and DOM parent traversal.
- [ ] Add Event subclasses / CustomEvent and complete standards-compatible prototype and timestamp behavior.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation commits: `cb02c985bd3dcb35769e83bdd3331c93d071064d`, `71d84ab64e64170145f5f000902048fab63e7e0f`.
Regression test commit: `3299d8a9b4406f429b3ada93f36897bdfded4ab2`.

Scope note: the Event constructor is a focused initial implementation. Tree propagation and enforcement of stop flags remain outstanding.


### 1006.7c follow-up — DOM event propagation path and phases (2026-12-21)

- [x] Retain the Window and Document EventTarget objects in the DOM bridge and derive an event path from Element parent relationships.
- [x] Include Document and Window in the path for connected elements; keep detached element subtrees isolated from the document path.
- [x] Dispatch capture listeners from outer ancestors towards the target, then target capture/non-capture listeners, then bubble listeners when `bubbles` is true.
- [x] Update `currentTarget` and `eventPhase` as dispatch moves through capture, target, and bubble phases.
- [x] Enforce `stopPropagation()` across path traversal and `stopImmediatePropagation()` within the current target; preserve remaining target listeners after target-level `stopPropagation()`.
- [x] Add colocated regression coverage for phase order, bubbling, ancestor stop, and immediate stop in `page_pipeline_test.go`.
- [ ] Cover mutation of the DOM ancestry during dispatch, composed/shadow-tree behavior, and standards-complete Event dispatch edge cases.
- [ ] Implement Event.prototype / CustomEvent / AbortController and page teardown listener cleanup.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and verify exact-head CI.

Implementation commits: `91fcefea43bcfe9855c7abe7e3f21f0a3db7a3ad`, `1c112148a80b0b1bdda814249c2f26a9f4f47b53`.
Regression test commit: `676a9b223c27f9dfa7978f6fa3d0fac7138b0bb3`.

Compatibility boundary: this is a minimal light-DOM propagation path over the existing Element parent model. It does not yet model shadow roots, composed paths, or non-Element DOM nodes as intermediate EventTargets.


### 1006.7c follow-up — connected-path snapshots and legacy event bubbling (2026-12-21)

- [x] Preserve the propagation path snapshot when a listener reparents the target during dispatch; later phases continue along the path captured at dispatch start.
- [x] Verify connected Element events reach Window and Document during capture and bubble.
- [x] Verify non-bubbling events still traverse ancestor capture listeners but do not invoke ancestor bubble listeners.
- [x] Correct the legacy object-event path to honor its `bubbles` property instead of treating every legacy event as bubbling.
- [x] Add colocated regression cases in `page_pipeline_test.go`.
- [ ] Expand mutation coverage for ancestor removal/reparenting at multiple phases and listener registration/removal while dispatching.
- [ ] Implement Event.prototype / CustomEvent / AbortController and page teardown listener cleanup.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation fix: `574341cfc84a62b1e1cd2d77c9b1f1250d5b345a`.
Regression test: `65747c92b7c33967e19b4f07e9fdd7058d6824cf`.


### 1006.7c follow-up — CustomEvent detail (2026-12-21)

- [x] Expose a constructable global `CustomEvent(type, init)` using the same private Event state and dispatch semantics as `Event`.
- [x] Initialize `detail` from the options dictionary, defaulting to `null`.
- [x] Expose `detail` as a readonly own accessor so listener code can inspect payloads without mutating the event's stored detail.
- [x] Add colocated coverage for detail payload, event flags, dispatch, and readonly assignment behavior.
- [x] Add Event.prototype / CustomEvent.prototype inheritance and move methods and readonly state accessors to prototypes.
- [ ] Implement native AbortController / AbortSignal, composed path / shadow-tree behavior, and page teardown listener cleanup.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation: `473abb9742ed91973403dca04702efefd68b5287`.
Regression test: `d7a94a55cd48cfec19b1ca7c5be9c94d16c86117`.

Compatibility boundary: this is a minimal CustomEvent constructor; it does not yet establish the standards-complete Event subclass prototype chain.


### 1006.7c follow-up — Event prototype methods and CustomEvent inheritance (2026-12-21)

- [x] Move `preventDefault()`, `stopPropagation()`, and `stopImmediatePropagation()` from per-instance own properties onto `Event.prototype`.
- [x] Resolve private event state from the method receiver so inherited methods retain per-instance behavior.
- [x] Link `CustomEvent.prototype` to `Event.prototype` while preserving the CustomEvent constructor's own prototype object.
- [x] Extend CustomEvent regression coverage for `instanceof Event`, prototype inheritance, and absence of per-instance method copies.
- [x] Repair the CustomEvent Go test's raw JavaScript string delimiters before extending the assertions.
- [ ] Move readonly Event state accessors from instance objects to Event.prototype and CustomEvent.detail to CustomEvent.prototype.
- [x] Implement native AbortController / AbortSignal and page teardown listener cleanup.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation: `d3ccbc7e1b9cc149afa90ec9e9a7f75bb6ba0972`.
Regression test: `d71a2f38384bcf20264ae4060f44cd69a76b7e41`.

Compatibility boundary: Event state accessors are still installed per instance; prototype methods and the CustomEvent-to-Event prototype chain are now shared.


### 1006.7c follow-up — Prototype-backed readonly Event state (2026-12-21)

- [x] Move Event readonly state accessors (`type`, `bubbles`, `cancelable`, `composed`, `target`, `currentTarget`, `eventPhase`, `defaultPrevented`, `isTrusted`, `timeStamp`) onto `Event.prototype`.
- [x] Resolve accessor values through the receiver's private event-state record, preserving live dispatch updates.
- [x] Store CustomEvent detail in the private event state and expose it through a readonly `CustomEvent.prototype.detail` accessor.
- [x] Extend regression coverage to ensure event properties are inherited rather than copied onto each instance.
- [ ] Add native AbortController / AbortSignal constructors and wire signal abort to listener lifecycle.
- [ ] Add page teardown cleanup for signal hooks and listener registries.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation: `10a2d19aaf4c86e6c2b9f2a734796c09bfd6eacf`.
Regression test: `678f2b9b0ff56e61639a0de683b0520632a0aaf2`.

Compatibility boundary: Event timestamps remain a placeholder value; native AbortController / AbortSignal constructors and composed-path/shadow-tree semantics remain future work.


### 1006.7c follow-up — AbortController / AbortSignal baseline (2026-12-21)

- [x] Add constructable `AbortController` with a stable readonly `signal` accessor.
- [x] Add non-publicly-constructable `AbortSignal` instances with readonly `aborted` and `reason` accessors.
- [x] Dispatch one `abort` event on the shared EventTarget implementation and make repeated `abort()` calls idempotent.
- [x] Support explicit abort reasons and a default `AbortError` reason.
- [x] Implement `signal.throwIfAborted()`.
- [x] Wire `addEventListener({ signal })` to automatically remove registrations on abort, using the existing signal hook cleanup path.
- [x] Add colocated coverage for abort event dispatch, reason, readonly state, idempotency, throwIfAborted, and automatic listener removal.
- [x] Validate default abort reason, stable controller.signal identity, and illegal direct AbortSignal construction in regression tests.
- [ ] Add bridge/page teardown cleanup for outstanding signal hooks and listener registries.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation: `61125ab27e3dc6e3bd8f880137c58127ba6acf97`, `38ac3fdcaab21a2e22fb5b581cec51ba0f26d37d`, `31b02bbacd8d704127e956c72db901f7e523cf21`, `c29e98a448e2e7c4d624d1a315371cd4c8356c6c`.
Regression tests: `bb639870cb2d5c7644ff214dedd9468ecbb0bb60`, `144e3f8ff029029a1c3cf23712fccd7b99f65d45`.

Compatibility boundary: this is the minimal AbortController surface needed by DOM listener options; static AbortSignal helpers, DOMException integration, and page teardown ownership remain future work.


### 1006.7c follow-up — DOM bridge teardown ownership (2026-12-21)

- [x] Add idempotent `jsDOMBridge.Close()` to detach every registered AbortSignal abort hook and clear listener, event-state, signal, controller, and DOM-wrapper registries.
- [x] Reject new EventTarget registrations and dispatch attempts after bridge shutdown.
- [x] Add a Runtime-owner shutdown cleanup callback that executes on the Runtime-owning goroutine, including when initialization fails after creating the bridge.
- [x] Wire parser-script session bridge cleanup to the Runtime-owner shutdown lifecycle, covering page close and replaced navigation realms through the existing owner close path.
- [x] Add colocated tests for direct bridge teardown, hook detachment, repeated close, and exactly-once Runtime-owner cleanup.
- [x] Verify Runtime-owner cleanup executes after initialization failure; candidate navigation cancellation and owner replacement reuse the same shutdown path.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation: `27d7c5f8b22317362bdc6c90a76d9b39fc44caf2`, `5e5005fd1d2016baec5a1ae4b9db76c84653f0c9`, `92a81d7b508c28bf93aba9f51c02dc8f82f5c2d1`, `606b4e65c56262f573660fb77d4051f68564fd5b`.
Regression tests: `90b51e065faa7afa7b6338b9506368ef59a14858`, `7a462cc1df963ffd6ceaa9072869022c3005249e`, `c9b4820e45e0bc33352b21441360f17b397d3847`, `e4df5f4d51e0cd1c915a2b13252333601f26fc50`.

Lifecycle boundary: cleanup is owner-thread serialized and clears bridge-owned registries. It does not invalidate arbitrary JavaScript references already exported by user code; the Runtime itself becomes unreachable when the owner exits.


### 1006.7c follow-up — Event.composedPath baseline (2026-12-21)

- [x] Capture the dispatch-time propagation path in private Event state.
- [x] Expose `Event.prototype.composedPath()` during listener execution.
- [x] Return an empty path outside active dispatch and clear the snapshot after dispatch completes.
- [x] Add colocated coverage across capture, target, and bubble listeners, including connected Document and Window ancestry.
- [ ] Extend path construction for ShadowRoot retargeting and composed/non-composed boundary rules when shadow DOM support is introduced.
- [ ] Run focused tests, full CGO-disabled suite, race detector, vet, and exact-head CI verification.

Implementation: `b5222f163e6cbe726d4962827cca7f60cd3ac600`.
Regression test: `14b69c3922ecd98edccdc4ba8d79266441982c65`.

Compatibility boundary: this exposes the current light-DOM dispatch path only; it is not yet a complete Shadow DOM composed-path algorithm.

### 1006.7c follow-up — Event listener mutation during dispatch (2026-12-21)

- [x] Verify that dispatch uses a stable listener snapshot: listeners added by a callback do not run in the current dispatch.
- [x] Verify that a listener removed before its turn is skipped even though it existed in the initial snapshot.
- [x] Verify that a newly registered `once` listener runs on the next dispatch and is then removed.
- [x] Keep the regression in the existing `page_pipeline_test.go` module test file.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; repair failures without stopping subsequent development.

Regression test commit: `4bc28bfb2a1a15b261ced5f9135d0e43b61d6413`.

Compatibility note: this locks down the existing snapshot-and-live-registration-check behavior; it does not claim complete DOM event listener semantics (for example, shadow-tree retargeting and full browser event-handler attributes remain outside this increment).

### 1006.7c follow-up — Propagation stop boundaries and listener exception isolation (2026-12-21)

- [x] Verify ancestor-capture `stopPropagation()` prevents reaching the target and later ancestors.
- [x] Verify target-capture `stopPropagation()` still permits other listeners on the same target, while preventing bubbling.
- [x] Verify `stopImmediatePropagation()` suppresses remaining listeners and the `on<type>` handler on the current target.
- [x] Verify a throwing listener does not abort dispatch or prevent later listeners from running.
- [x] Keep the regression coverage in `page_pipeline_test.go`.
- [ ] Verify focused and full CI results for the exact main-branch head; fix failures and continue the plan.

Test commits: `d4211a4170ed0b152af9c3e526fbfc3786a9a8f9`, `ac04125b59b1c929d50b9430117ea3a457b24ff8`.


### 1006.7c follow-up — Reentrant and sequential Event dispatch (2026-12-21)

- [x] Verify dispatching the same Event recursively from a listener throws a TypeError.
- [x] Verify dispatching a different Event from inside a listener remains supported.
- [x] Verify the original Event can be dispatched again after its first dispatch completes.
- [x] Verify redispatch updates the Event target to the new dispatch target.
- [x] Keep the tests in the existing `page_pipeline_test.go` module test file.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `54fec3f526eab7a002f3791529188c096ac04bfe`.


### 1006.7c follow-up — AbortSignal cancellation during active dispatch (2026-12-21)

- [x] Verify aborting a signal from an earlier listener removes a later listener in the same dispatch before its turn.
- [x] Verify the signal's `abort` event is dispatched with the signal as its target.
- [x] Verify abort is idempotent and the aborted listener remains detached on subsequent target dispatches.
- [x] Verify the supplied abort reason remains observable.
- [x] Keep the regression coverage in `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `b3c2451f9e910ca62a3c359aaab954c745bbd561`.


### 1006.7c follow-up — Event dispatch state cleanup on unexpected exit (2026-12-21)

- [x] Add deferred cleanup for transient Event dispatch state (`currentTarget`, `eventPhase`, `dispatching`, and propagation path).
- [x] Preserve the dispatch target and cancellation result while ensuring cleanup also runs on unexpected Goja/runtime panics.
- [x] Add a regression test using a throwing `on<type>` property accessor, then verify the same Event can be dispatched again.
- [x] Keep regression coverage in `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Implementation commit: `12b20c8cee41ddfee04c4833cf3f653a64027fa2`.
Regression test commit: `3412ba7d2639487a47bce1641a5564841d085035`.


### 1006.7c follow-up — Event path snapshot during DOM reparenting (2026-12-21)

- [x] Add a regression test where an ancestor capture listener removes the target and reparents it to a different ancestor.
- [x] Verify dispatch continues along the original precomputed path: target and original ancestors receive the event, while the new ancestor does not.
- [x] Verify the DOM mutation itself takes effect after dispatch.
- [x] Keep coverage in `page_pipeline_test.go`; the existing path snapshot implementation required no production change for this case.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `85592a3076b4debfe2ecc415be0e888685bf99a5`.


### 1006.7c follow-up — Recompute propagation path between dispatches (2026-12-21)

- [x] Add a regression test that detaches an ancestor subtree and dispatches a bubbling event from its descendant.
- [x] Verify the detached subtree receives the event but `document` and `window` do not.
- [x] Reattach the subtree and verify the next dispatch reaches the newly connected `document` and `window` path.
- [x] Confirm propagation path is recomputed per dispatch while each individual dispatch retains its own path snapshot.
- [x] Keep the regression coverage in `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `ae7c451e292f53c36abf6f7d2bff39c68d8dc47b`.


### 1006.7d follow-up — AbortController retained after bridge teardown (2026-12-21)

- [x] Fix `AbortController.abort()` so a controller retained by page script becomes a harmless no-op after its DOM bridge has closed.
- [x] Avoid looking up cleared controller/signal registries after teardown; this aligns abort with the existing closed-target `dispatchEvent` behavior.
- [x] Reuse `TestDOMBridgeCloseReleasesEventTargetAndAbortHooks`, which calls `abort()` after close and asserts the script completes without error.
- [x] Verify the existing detached-subtree test covers fresh path computation after reattachment.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Implementation commit: `283279db30181d83ab1946bd975ed65947ff8fe2`.


### 1006.7d follow-up — EventTarget listener property getter isolation (2026-12-21)

- [x] Contain exceptions thrown by an object listener's script-defined `handleEvent` getter.
- [x] Contain exceptions thrown by a target's script-defined `on<type>` property getter.
- [x] Report both getter failures through the browser event loop's bounded error reporting queue.
- [x] Continue dispatching subsequent listeners and preserve the dispatch result when a listener getter throws.
- [x] Add focused coverage in `page_pipeline_test.go` without creating another test file.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Implementation commit: `90477b86dadb9d8a8d46dbfe5b649f240880f01a`.
Regression test commit: `d726c419117ee4512f0caf616b08e12f3f389078`.


### 1006.7d follow-up — Listener dispatch state restoration and synthetic event accessors (2026-12-21)

- [x] Move non-native event `preventDefault` property lookup behind the safe getter boundary.
- [x] Safely read synthetic event `cancelable` before honoring cancellation.
- [x] Restore passive-dispatch state and the temporary `preventDefault` override with deferred cleanup on normal return, returned listener errors, or unexpected host panic.
- [x] Route listener and accessor failures through the bounded event-loop error reporter.
- [x] Add a regression test proving a throwing synthetic `preventDefault` getter does not prevent later listeners from running.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Implementation commit: `3e56b8795b85e05e69d783aab45a43ed61f30d88`.
Regression test commit: `91ba8a16204801faca37967e77e2986b614077da`.


### 1006.7d follow-up — Resolve object EventListener at dispatch time (2026-12-21)

- [x] Stop evaluating an object listener's `handleEvent` property during `addEventListener` registration.
- [x] Retain object listeners and resolve the current `handleEvent` value when dispatch occurs, allowing dynamic getters and late method assignment.
- [x] Preserve the listener object as the callback receiver (`this`).
- [x] Add a focused regression test asserting zero getter reads at registration, one read at dispatch, and correct `this` binding.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Implementation commit: `73587cac4b7c911aceb8bf7f1e978fe722dfb3bf`.
Regression test commit: `68bb26dcd7a4034987ac252217af181b348a9075`.


### 1006.7d follow-up — Dynamic and once object listeners (2026-12-21)

- [x] Verify an object listener can replace its `handleEvent` method between dispatches and that the next dispatch resolves the replacement.
- [x] Verify a `once` object listener is unregistered before callback invocation, preventing recursive dispatch from invoking it again.
- [x] Keep both regression cases in the existing consolidated `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `ef74e9ac564862ba0c9cc125cc4c5d0213d31ca1`.

### 1006.7e follow-up — AbortSignal cleanup failure isolation (2026-12-21)

- [x] Remove the target listener registration before attempting to detach its AbortSignal hook.
- [x] Safely resolve a user-provided `removeEventListener` accessor; report accessor failures through the bounded event-loop error reporter.
- [x] Contain panics and returned errors from AbortSignal hook removal so once-listener dispatch continues and the removed listener is not invoked again.
- [x] Add a regression test where a once listener's signal exposes a throwing `removeEventListener` getter; verify following listeners and subsequent dispatches remain correct.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Implementation commit: `59d88ae75680956db7733f93dab35cc687a162b7`.
Regression test commit: `7a21d5cfc020290c18290b18466648e90d9ddda6`.

### 1006.7e follow-up — once + passive + AbortSignal interaction (2026-12-21)

- [x] Cover a cancelable event handled by a listener registered with all three options: `once`, `passive`, and `signal`.
- [x] Verify passive `preventDefault()` does not cancel the event.
- [x] Abort the associated controller from inside the callback and verify the once listener is not invoked on a subsequent dispatch.
- [x] Keep the regression test in the consolidated `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `7cb58ea981974cc3927417a0839c5120d57f8262`.

### 1006.7e follow-up — already-aborted and duplicate-signal registration (2026-12-21)

- [x] Verify an already-aborted signal prevents listener registration.
- [x] Verify duplicate callback + capture registration is ignored and retains the first registration's signal.
- [x] Verify aborting the ignored second signal does not remove the listener, while aborting the original signal does.
- [x] Keep both AbortSignal regression scenarios in `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `aa688f505ee3a94dbc3e6f9f994651b092a0ec1a`.

### 1006.7e follow-up — synchronous AbortSignal-like registration callback (2026-12-21)

- [x] Cover a custom AbortSignal-like object whose `addEventListener("abort", ...)` invokes the callback synchronously during target listener registration.
- [x] Verify the target listener is removed before the registration call returns and is not invoked by a later dispatch.
- [x] Verify the matching abort hook is cleaned up exactly once.
- [x] Keep the regression test in `page_pipeline_test.go`.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI; fix failures and continue.

Regression test commit: `f3625a7f577fcfe64517a32af27c1c9aeae326d3`.


### 1006.7b follow-up — PromiseRejectionEvent conformance (2026-12-21)

- [x] Construct rejection lifecycle notifications as PromiseRejectionEvent instances inheriting from Event.
- [x] Route notifications through window.dispatchEvent so standard Event state, target, currentTarget, eventPhase, and post-dispatch reset semantics are applied.
- [x] Preserve Promise and reason identity and expose them as readonly event properties.
- [x] Extend the existing rejection-event test to verify instanceof, dispatch state, cancellation, and post-dispatch state cleanup.
- [ ] Add configurable host-console reporting for uncanceled unhandledrejection events.
- [ ] Run focused/full Go tests, race detector, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.


### 1006.7c follow-up — Event.timeStamp time-origin semantics (2026-12-21)

- [x] Capture a monotonic time origin when the DOM bridge is created.
- [x] Store each Event's timestamp at construction as elapsed milliseconds from that realm's time origin.
- [x] Expose timeStamp through the readonly Event.prototype accessor for Event, CustomEvent, and PromiseRejectionEvent instances.
- [x] Extend the existing Event constructor regression to verify a non-negative timestamp and readonly prototype descriptor.
- [ ] Run focused/full Go tests, race detector, vet, CGO-disabled checks, and exact-head cross-platform CI.


### 1006.7c follow-up — AbortController undefined-reason default (2026-12-21)

- [x] Match the optional reason default when `AbortController.abort()` is called with no argument or an explicit `undefined`.
- [x] Preserve explicitly supplied non-undefined reasons, including `null`.
- [x] Extend the existing AbortController lifecycle test in `page_pipeline_test.go` to cover both no-argument and explicit-undefined calls.
- [ ] Run focused event tests, full CGO-disabled suite, race detector, vet, and exact-head cross-platform CI.

Implementation and regression test: `a1e293f922526276defb06b52e6e06365816c513`.

### 2026-12-21 verification checkpoint

- [x] Record the EventTarget listener-reference cleanup regression scope and its colocated tests in `1006-event-listener-reference-release.md`.
- [x] Record PromiseRejectionEvent dispatch behavior and the remaining host-console reporting gap in `1004-promise-rejection-lifecycle.md`.
- [ ] Run focused event and Promise rejection tests, full `CGO_ENABLED=0 go test ./...`, race tests, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Obtain exact-head Ubuntu, macOS, and Windows CI results; the previously observed run was queued on all three platforms and is not accepted as validation.
- [ ] Continue Stage 1006.7 host-operation completion adapters, runtime lifecycle/shutdown races, and composed/shadow-tree event behavior after the current validation checkpoint.

Latest documentation-only commits: `b743d70b86c8a538f0d0f62b6c4dfbe2cbd30906` and `d8a35669a0cfe99ecdb56d43a97b5539b9d48b74`.

## Increment — Runtime event-loop resource cleanup (2026-12-21)

- [x] Page Runtime owner cleanup now closes the DOM bridge and then releases all event-loop-owned queues, callbacks, Promise lifecycle maps, and retained diagnostic slices.
- [x] Event-loop task and microtask enqueue APIs reject work after shutdown.
- [x] Regression coverage remains colocated in `page_pipeline_test.go`.
- [ ] Verify shutdown cleanup with full/race tests and all platform CI.


### 1006.7d follow-up — host completion queue shutdown race (2026-12-21)

- [x] Serialize host-completion enqueue with final queue shutdown/drain using a dedicated mutex.
- [x] Mark the completion queue closed before draining so producers that raced with Runtime shutdown cannot append retained work after cleanup.
- [x] Drain pending completions and release their payload and apply-closure references when the Runtime owner exits.
- [x] Add a colocated regression test that blocks the owner in an interruptible Runtime completion, races multiple host producers, closes the owner, and verifies the pending queue is empty and rejects later submissions.
- [ ] Run focused owner tests, full CGO-disabled tests, race detector, vet, and exact-head Ubuntu/macOS/Windows CI.


### 1006.7e follow-up — resource batch concurrency boundary (2026-12-21)

- [x] Keep network fetch work on host goroutines and never transfer Runtime-bound values across the resource boundary.
- [x] Introduce bounded parallel fetch for independent image requests; only opt-in concurrency-safe fetchers are used concurrently.
- [x] Process completed resource results on the navigation goroutine in discovery order, preserving discovery-order page resource and observer callback ordering.
- [x] Route bounded async classic-script fetch results through the owning Runtime's host-completion queue; only the owner applies completion callbacks, and navigation code commits resources and executes scripts through the owner request path.
- [x] Allocate completion IDs monotonically per Runtime owner, preserve fetch-completion ordering, and surface owner shutdown / queue submission failures to navigation.
- [x] Avoid closing the result channel before queued owner completions are applied; navigation waits for the expected completion count and exits on cancellation or owner shutdown.
- [x] Add colocated coverage for fast-before-slow delivery, end-to-end async script execution order, and owner-shutdown behavior.
- [ ] Verify focused tests, race detector, vet, and exact-head Ubuntu/macOS/Windows CI.


### 1006.7f follow-up — async script host completion delivery (2026-12-21)

- [x] Async script network workers no longer publish browser-visible results directly to the navigation consumer; they enqueue Go-owned completion snapshots for the matching Runtime owner.
- [x] Completion callbacks run on the Runtime owner goroutine and publish into a bounded, pre-sized navigation result channel; they do not carry Goja values across goroutines.
- [x] The navigation goroutine remains responsible for committing fetched resources, dispatching request observers, and scheduling script execution through `doForGeneration`.
- [x] Use a per-owner atomic completion sequence to prevent ID collisions between separate completion producers.
- [x] Handle owner shutdown and queue-full submission by surfacing an error without blocking the fetch workers.
- [x] Ensure cancellation joins host fetch workers without waiting for a result channel that may contain owner-dropped completions.
- [ ] Run focused navigation/owner tests, full CGO-disabled suite, race detector, vet, and verify all CI platforms.


### 1006.7g follow-up — script-to-script Microtask checkpoint contract (2026-12-21)

- [x] Audited the production path: `executeDocumentScripts` enqueues each classic script as an event-loop task on the persistent Runtime owner.
- [x] Confirmed `browserEventLoop.runNextTask` calls `performMicrotaskCheckpoint` before returning, so the next classic script cannot begin before the previous script's queued jobs drain.
- [x] Added an integration regression in `page_pipeline_test.go`: the first script queues a microtask and the second script fails unless that microtask has run; final order is asserted.
- [ ] Validate the new regression and existing async/defer ordering tests locally or via exact-head CI.


### 1006.7h follow-up — document readiness and lifecycle event dispatch (2026-12-21)

- [x] Store document readiness state on the Runtime-owned DOM bridge and expose it as a getter.
- [x] Transition document to `interactive` and dispatch `readystatechange` before defer scripts; dispatch `DOMContentLoaded` after defer scripts.
- [x] Dispatch `readystatechange` then `load` on window after navigation commit.
- [x] Transition document to `interactive` before deferred scripts; dispatch `DOMContentLoaded` after deferred scripts.
- [x] Execute listeners and their microtask checkpoint through the same generation-bound Runtime owner.
- [x] Add a colocated integration regression asserting initial `loading`, lifecycle target/state/order, and the microtask boundary before window `load`.
- [x] Bound post-commit window-load dispatch independently from the navigation caller context.
- [ ] Audit reentrant navigation and error behavior; align async/defer/resource timing with browser semantics.
- [ ] Run focused and full validation plus exact-head multi-platform CI.

Lifecycle implementation commits: `a94dcc55c3ab`, `fadb1eada565`, `59dfc602bbb6`, `9b0313b1b17f`.
Lifecycle regression commits: `e52dbe00a5f3`, `7ce258482d17`, `6d84052f15a1`, `e326cf08d739`, `e188d9207b46`.


### 1006.7i follow-up — async script tasks versus DOMContentLoaded (2026-12-21)

- [x] Keep external async fetch workers independent from parser/defer progression.
- [x] Apply completed fetches only through the matching Runtime Owner, at safe task boundaries.
- [x] Allow DOMContentLoaded after defer scripts while slower async scripts remain pending.
- [x] Keep pending async scripts ahead of navigation commit and window load.
- [x] Cover concurrent and sequential fetcher paths with lifecycle-order regression tests.
- [ ] Review error reporting and exact browser task-source semantics; validate CI and race behavior.
