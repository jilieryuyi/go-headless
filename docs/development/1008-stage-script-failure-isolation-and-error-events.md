# Stage 1008 — Script failure isolation and element error events

**Status: IMPLEMENTATION IN PROGRESS; focused regression coverage added; full verification pending.**

## Finding

The current navigation script scheduler returns a navigation error when an external async script fetch fails, when an async completion cannot be committed, or when script execution fails. The same fail-fast path is used for parser-blocking and deferred classic scripts. This couples an individual script failure to candidate navigation failure and prevents later scripts and document lifecycle events from progressing.

Browser script processing treats an individual classic-script fetch or execution failure as a script error. It reports the failure through the script element's error event and continues the applicable parser/defer/async scheduling path; cancellation, Runtime-owner shutdown, resource-budget exhaustion, and invalid candidate state remain navigation-fatal conditions.

## Scope and acceptance criteria

- [x] Define a typed distinction between recoverable classic-script failures and fatal navigation/runtime failures; cancellation, owner shutdown, script-source limits, aggregate/per-resource budget exhaustion, incomplete fetch responses, and candidate/commit invariants remain fatal. Scheduler invariant failures are also fatal.
- [x] Add Runtime-owner dispatch of a non-bubbling, non-cancelable `error` event at the originating script element; listener microtasks are checkpointed.
- [x] Isolate ordinary async fetch failures, continue sibling workers, decrement once per delivered completion, and retain the deferred worker-join path for fatal exits. Mixed success/failure regression coverage is added.
- [x] Continue parser-blocking and deferred scheduling after recoverable fetch/execution failures, draining ready async completions at each script boundary. A defer-fetch failure followed by a successful defer sibling is covered.
- [x] Failed scripts are no longer appended to successful `candidate.scripts` diagnostics. A separate bounded script-error diagnostic is deferred pending review of the existing resource-error model.
- [x] Preserve DOMContentLoaded and window load progression after recoverable parser-blocking script failures; the real-navigation regression verifies both events. [ ] Verify window load still waits for every external async fetch to settle after a mixed async failure.
- [x] Add colocated regression cases to `page_pipeline_test.go` for async fetch rejection with a successful sibling, parser-blocking execution exception and fetch failure followed by a later script, defer fetch failure followed by later defer execution, error-event target/type/bubbling behavior, listener-exception isolation, aggregate budget classification, navigation cancellation with async request cancellation, Runtime Owner shutdown, and async load-event waiting.
- [x] Runtime Owner shutdown is covered by `TestExecuteDocumentScriptsStopsRequiredFetchWhenRuntimeOwnerCloses`, which closes the owner while async and required defer fetches overlap and verifies execution aborts, fetches stop, and no resources commit.
- [x] Keep tests in the existing consolidated test file; no separate test file was created for this stage.
- [x] Define invalid external script URL handling as a recoverable script-local failure; add a regression proving its element receives one `error` event and later parser scripts still execute.
- [x] Extend `TestNavigateWaitsForAsyncScriptsBeforeWindowLoad`: assert the failed script's own non-bubbling, non-cancelable `error` event, while navigation and window `load` still wait until a slower async sibling settles and executes.
- [ ] Run focused script/event tests, `CGO_ENABLED=0 go test ./...`, race tests, `CGO_ENABLED=0 go vet ./...`, and exact-head Ubuntu/macOS/Windows CI. Fix failures and continue.

## Implementation design from the source audit

The implementation must preserve the current owner-thread boundary. The fetch goroutines in `startAsyncScriptResourceFetches` may only produce `completedScriptFetch` values; they must never create DOM wrappers, dispatch JavaScript events, mutate `candidate`, or invoke the script executor.

### Execution and event boundary

- Both the `execute` closure in `ExecuteDocumentScripts` and `parserScriptExecutionSession.Execute` must append `ScriptExecution` diagnostics only after `runNextTask` succeeds, so failed scripts are not represented as successful executions.
- Add a parser-session helper that accepts the originating `*xhtml.Node`, enters `owner.doForGeneration`, obtains the stable element wrapper through `bridge.elementValue(&Element{node: node, document: document})`, creates a plain `Event("error")`, and dispatches it on that element. The event must be non-bubbling and non-cancelable. Run the existing microtask checkpoint after dispatch, consistently with lifecycle dispatch.
- A detached script element remains a valid EventTarget: dispatch the non-bubbling error event on its stable wrapper without attempting ancestor propagation. Owner closure and generation mismatch remain fatal.
- Keep event-listener exceptions on the existing DOM listener reporting path; do not turn a listener exception into a second navigation failure.

### Failure classification and scheduler accounting

- Keep cancellation/deadline errors, `errPageRuntimeOwnerClosed`, resource-budget errors, incomplete fetched-resource records, and candidate commit/integrity errors fatal.
- Treat an ordinary external fetch failure and a JavaScript executor exception as a recoverable script failure. Invalid script URLs and missing base URLs need an explicit policy and tests; they must not accidentally mask context cancellation or budget exhaustion.
- In `processAsyncCompletion`, decrement the outstanding count exactly once for every received completion, including recoverable fetch, commit-policy, and execution failures. A recoverable failure dispatches the originating element's error event and returns success to the scheduler so siblings continue. A fatal failure still aborts navigation and the deferred cleanup must cancel and join the worker group.
- Await `asyncDone` only after all completion messages have been consumed; surface a worker-group fatal error even if individual script failures were recovered.
- For parser-blocking and defer scripts, recover only the script-local failure, dispatch the element error event, then advance to the next script in that class. Preserve parser pause/resume invariants and document order.
- For async scripts, preserve completion-order execution and ensure each completion has one terminal accounting path. `asyncRemaining` must not be decremented by both a recoverable handler and a shared completion-finalizer.

### Required test assertions

- Assert the failing element receives exactly one `error` event, the event target/currentTarget is that element, `bubbles === false`, and an ancestor does not receive it.
- Assert a failed script is absent from successful `candidate.scripts` diagnostics while later successful scripts remain present and execute in order.
- Assert mixed async success/failure reaches completion without hanging, still waits for every async fetch, and dispatches only the failing element's error.
- Assert fatal cancellation, owner shutdown, and source-budget exhaustion remain navigation errors and still join workers.

## Explicit non-goals

This stage does not add module scripts, dynamic import, full browser console formatting, source maps, or complete WHATWG task-source scheduling. It does not make resource-budget or navigation cancellation failures recoverable.

## Dependencies

- Stage 1006 Runtime Owner and EventTarget dispatch.
- Stage 1007 async completion pumping, worker joining, and shared source budgets.

## Progress record

- 2026-12-21: Audited `javascript.go` async completion and script execution paths. The current implementation returns immediately on individual async fetch/commit/execution errors and on parser-blocking/defer script execution errors. Recorded this stage to separate recoverable script errors from navigation-fatal infrastructure failures before changing scheduling behavior.
- 2026-12-21: Completed a second source-level design pass. Identified the pre-execution success-diagnostic append, the originating DOM node available on each `pageScript`, the existing stable `jsDOMBridge.elementValue` wrapper cache, and the exact async completion/worker-join boundary.
- 2026-12-21: Implemented typed resource/script budget failures and explicit recovery classification. Ordinary network/HTTP/script execution failures are recoverable; cancellation, Runtime-owner closure, source/resource budgets, and scheduler invariants remain fatal.
- 2026-12-21: Updated async workers to continue after ordinary per-script fetch errors, account for each delivered completion exactly once, and retain cancellation plus worker joining on fatal exits. Parser-blocking and defer loops now report recoverable failures and advance while continuing to pump ready async completions.
- 2026-12-21: Added colocated tests for real `Page.Navigate` recovery after external parser-blocking fetch failure and inline execution exception, subsequent parser script execution, DOMContentLoaded/window load, failed parser-script diagnostic exclusion, async sibling recovery, defer-fetch recovery, non-bubbling error-event semantics, typed fatal/recoverable classification, and aggregate async source-budget exhaustion. Async navigation cancellation/worker request cancellation, Runtime Owner shutdown during overlapping fetches, async load-event waiting after mixed success/failure, and error-listener exception isolation now have colocated regression coverage. Full Go test, race, vet, and exact-head CI verification have not yet completed.

- 2026-12-21: Re-audited the async completion drain and load-event boundary against the mixed-failure integration test. Confirmed the test holds one async fetch open while a sibling returns HTTP 404, asserts navigation does not finish early, then releases the sibling and verifies both script execution and the window `load` event. Recorded this as completed regression coverage; full exact-head validation remains pending.
- 2026-12-21: Strengthened the mixed async failure integration test to register an error listener on the failed script element and assert target/currentTarget identity plus non-bubbling/non-cancelable flags, alongside the slow-sibling and window-load wait assertions. The regression remains in the existing `page_pipeline_test.go`.

- 2026-12-21: Continued main-branch maintenance after the script-error integration work. Fixed two Go compilation regressions in the bundled pure-Go JS runtime: passed the Runtime argument required by the shared-byte-store Atomics notification path, and corrected TypedArray `copyWithin` count calculation to use the project’s strict integer type without an unnecessary unsafe import. These fixes are committed as `84e8fae` and `eed68e2`. Exact-head CI for `eed68e24775b9f40eac6c0752c620ecc4fa1e464` is queued on Ubuntu, macOS, and Windows; no test/vet pass is claimed until those jobs complete.

- 2026-12-21: Added `TestExecuteDocumentScriptsRecoversInvalidExternalScriptURL` to the existing `page_pipeline_test.go`. An invalid external URL now has explicit regression coverage for exactly one element error event, successful later-script execution, and successful-script diagnostics; focused/full verification remains pending.

- 2026-12-21: Added `TestExecuteDocumentScriptsRecoversInvalidAsyncScriptURLAlongsideSibling` in the existing `page_pipeline_test.go`. It covers the concurrent async-fetch path: a malformed URL emits one script-element `error` event while a valid async sibling still fetches, executes, and is recorded. Focused/full tests and exact-head CI remain pending.

- 2026-12-21: Added `TestIsRecoverableClassicScriptFailureSeparatesScriptAndNavigationErrors` to the consolidated `page_pipeline_test.go`. The table locks down recoverable network/HTTP/script exceptions versus navigation-fatal cancellation, Runtime-owner shutdown, resource/source limits, and script infrastructure/commit invariants. Verification is pending exact-head CI.

- 2026-12-21: Added `TestExecuteDocumentScriptsContinuesAfterAsyncHTTPStatusFailure` in `page_pipeline_test.go`. It verifies an async script receiving HTTP 503 emits exactly one element `error` event, does not execute or enter successful script records, and does not prevent a valid async sibling from executing. The test uses a focused status-aware wrapper around the existing concurrent test fetcher; no new test file was introduced. Exact-head CI remains pending.

- 2026-12-21: Added `TestExecuteDocumentScriptsPumpsAsyncHTTPFailureDuringDeferredFetch` to the existing `page_pipeline_test.go`. It delays a defer resource while an async resource returns HTTP 503, then asserts the async element's single `error` event is processed before the deferred script starts, and `DOMContentLoaded` still dispatches. This covers the async-completion pump's recoverable-failure path while required work is in flight. Exact-head CI remains pending.

- 2026-12-21: Strengthened `TestStartAsyncScriptResourceFetchesTreatsAggregateBudgetAsFatal` to run a third, deliberately slow sibling alongside two successful fetches that exceed the aggregate source budget. The test now asserts the fatal budget error cancels the in-flight sibling and that the worker pool is fully joined (`active == 0`) before return. Delays separate the first reservation, second over-budget completion, and sibling cancellation to reduce scheduling flakiness. Exact-head CI is pending.

- 2026-12-21: Tightened `TestNavigateWaitsForAsyncScriptsBeforeWindowLoad`: the `window.load` listener now records whether the failed async script's element-level `error` event has already been observed. The existing end-to-end test therefore verifies both that navigation waits for the remaining async sibling and that its recoverable failure event is delivered before `window.load`. Exact-head CI remains pending.

- 2026-12-21: Fixed a Runtime Owner shutdown race in async script fetch delivery. A fetch completion accepted into the Host Completion queue could previously be discarded by the owner's final queue drain before its callback delivered the result, leaving the async result stream incomplete. Each accepted async fetch completion now races owner application against `owner.done` through a `sync.Once` delivery gate; shutdown produces `errPageRuntimeOwnerClosed` and cancels sibling workers. Added `TestStartAsyncScriptResourceFetchesDeliversWhenOwnerClosesAfterEnqueue` to deterministically hold the owner, queue a fetch completion, close the owner before application, and assert result delivery plus zero active workers. Exact-head CI remains pending.

- 2026-12-21: Expanded the Runtime Owner shutdown regression to three concurrently fetched async scripts. The test holds the owner until all three Host Completions are queued, then closes it before they can be applied and asserts all three distinct results are delivered exactly once as owner-closed failures and every fetch worker has exited. This covers fan-out shutdown, not only a single queued completion. Exact-head CI remains pending.


- 2026-12-21: Audited the multi-completion owner-shutdown delivery path and found that the owner-applied callback and the `owner.done` watcher could both write `completed.err` before competing through the `sync.Once` delivery gate. Changed each terminal path to build an independent result copy and let the delivery gate publish only one immutable result. This removes the shared-result write race without changing exactly-once delivery or worker cancellation semantics. Fix commit: `15e9db2471d27b502822fed153899035c1b7e36a`. Focused tests, race detector, full suite, vet, and exact-head CI remain pending.

- 2026-12-21: Added `TestStartAsyncScriptResourceFetchesRacesOwnerApplyAndShutdown` to the existing `page_pipeline_test.go`. Across 32 iterations it releases a Runtime-owner request concurrently with shutdown after an async fetch completion has been queued, accepting either valid terminal winner while requiring one result and zero remaining fetch workers. No new test file was added. Focused/full/race/vet and exact-head CI verification remain pending.

- 2026-12-21 follow-up: hardened the new shutdown race test to accept the documented Runtime Owner closed result when shutdown wins the in-flight request race, and added a post-coordinator nonblocking assertion against duplicate delivery. This makes the regression match both legal interleavings rather than assuming the request always wins. Focused/race/full/vet and CI verification remain pending.


- 2026-12-21 CI/build follow-up: removed an unused local `remaining` calculation from `fetchRequiredAndPump` in `javascript.go`. The fetch continues to receive `remainingSourceBytes`, which reserves room for all inline script sources and is enforced together with the navigation-wide child ResourceBudget. This is a compile-only repair; it deliberately does not widen the custom fetcher's per-response limit. Fix commit: `1f9f20ef5c7eb996968af7c974e8c3f4754e0834`. Exact-head Actions run `50782005385` remains queued; focused/full/race/vet verification is pending.
