# Stage 776 — Persistent Page.Eval JavaScript execution

**Status: implementation in progress — Stage 776.1 complete; exact-head CI pending**

## Goal

Add a public `Page.Eval(ctx, source)` API that evaluates JavaScript in the active page's persistent JavaScript realm. Evaluation must share the same `window`, `document`, global variables, DOM wrappers, and mutations as classic scripts executed during navigation.

Proposed public API:

```go
func (p *Page) Eval(ctx context.Context, source string) (any, error)
```

The returned value is the Go-exported result of Goja's last expression. This keeps the public API independent of Goja value types. JavaScript `undefined` maps to nil according to the documented conversion contract; object and array values use Goja's Export conversion. Functions and cyclic/unexportable values must have documented behavior and tests before finalizing the API.

## Design constraints and decisions

- **Persistent realm:** retain the runtime and DOM bridge on `Page`; do not create a fresh runtime for every Eval.
- **Navigation isolation:** every successful navigation creates a fresh realm bound to its newly parsed Document. Old globals must not leak into the new page.
- **Atomic installation:** execute the new document's supported scripts in a candidate runtime; publish its Document/runtime/current URL/status only after script execution succeeds. A failed navigation must not accidentally pair the previous Document with a partially initialized new runtime.
- **DOM callbacks:** script mutations during navigation remain coalesced according to the existing Navigate behavior. Mutations made by Eval after navigation must trigger the active page's OnChange callbacks through the same public DOM mutation paths.
- **Concurrency:** Goja Runtime is not concurrency-safe. Serialize Eval calls and coordinate Eval with Navigate/Close lifecycle operations; do not hold locks while invoking user callbacks if that can deadlock. Define callback reentrancy behavior explicitly.
- **Cancellation and limits:** use the existing interrupt mechanism with caller context, execution deadline, stack limit, and source-size limit. Ensure interruption goroutines are always stopped and joined.
- **Errors:** distinguish uninitialized page, nil context, empty source policy, parse/runtime exception, cancellation/deadline, and execution-limit errors with wrapped errors suitable for `errors.Is` where practical.
- **No implicit browser claims:** Eval does not add timers, event loop, layout flushing, module loading, async scheduling, or full browser APIs.
- **Documentation:** state that Eval executes trusted caller-supplied code with the page's privileges; it is not a sandbox for untrusted scripts.

## Acceptance criteria

- [ ] Public `Page.Eval(context.Context, string) (any, error)` API documented and exported.
- [ ] Eval before successful navigation returns a stable, documented error.
- [ ] Eval can read and mutate the active `document` and `window`.
- [ ] Global variables persist across multiple Eval calls.
- [ ] Eval sees globals established by inline and external classic scripts during Navigate.
- [ ] JavaScript values are converted to Go values with documented handling for primitives, arrays, objects, null, and undefined.
- [ ] Eval-originated DOM mutations invoke OnChange; no callback is emitted for read-only evaluation.
- [ ] Runtime exceptions include useful JavaScript error context.
- [ ] Context cancellation and execution timeout interrupt long-running JavaScript without leaving a watcher goroutine behind.
- [ ] Concurrent Eval calls are serialized and race-safe; Eval/Navigate overlap has deterministic behavior.
- [ ] Successful navigation resets the realm; globals from the prior page do not leak.
- [ ] Failed navigation does not leave Document and runtime out of sync.
- [ ] Integration tests remain colocated in root `page_test.go`; runtime-specific tests, if any, live beside the runtime implementation.
- [ ] README and architecture documentation describe the API, lifecycle, limitations, and security boundary.
- [ ] Roadmap and this plan record exact-head CI status; CI queue/failure does not block continued development.

## Incremental implementation sequence

### 776.1 — Runtime ownership and lifecycle
- [x] Refactor navigation script execution to construct and return a candidate runtime plus its bridge.
- [x] Store the active runtime/bridge on Page only when navigation commits successfully.
- [x] Ensure navigation with no executable scripts still installs an initialized runtime and DOM bridge.
- [x] Preserve existing OnLoad ordering and script semantics.
- [x] Add tests for navigation realm replacement and failed-navigation consistency.

### 776.2 — Public Eval API
- [ ] Implement Eval with context validation, active-runtime validation, serialized execution, interruption and resource limits.
- [ ] Define and test Go result conversion for primitive and structured values.
- [ ] Add tests for expression results, syntax/runtime errors, globals and page DOM access.
- [ ] Verify no-script pages can use Eval.

### 776.3 — DOM mutation and callback integration
- [ ] Ensure Eval mutations use existing bridge and DOM methods.
- [ ] Connect active document mutations to Page.OnChange without duplicating callbacks during navigation.
- [ ] Test read-only evaluation, single/multiple mutations and callback reentrancy expectations.

### 776.4 — Concurrency, lifecycle and hardening
- [ ] Serialize Eval calls and define deterministic interaction with Navigate.
- [ ] Test concurrent Eval, context cancellation, timeout and recovery with a subsequent Eval.
- [ ] Test successful navigation realm reset and failed navigation retaining a consistent active page.
- [ ] Review lock ordering and callback execution outside critical sections.

### 776.5 — Documentation and verification
- [ ] Update README and docs/architecture.md.
- [ ] Update roadmap and this plan with completed checkboxes, commit references and exact-head CI results.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` when execution environment permits; record unavailable local verification honestly.
- [ ] Continue next planned work regardless of CI queue or failure.

## Test organization

- Public API and navigation integration tests: root `page_test.go` (same directory/module as `page.go`).
- Keep tests for internal execution helpers next to their implementation if a separate helper file is introduced; do not create a distant test package solely for Eval.

## Baseline

- Planned against `main` at `8be2a64f350495d306eded93a362dc5f09b6878b`.
- Existing runtime is created inside `Page.executeDocumentScripts` in `javascript.go` and currently discarded after navigation.
- Existing `runPageJavaScript` already has context interruption and the page-script runner has source-size, total-size, execution-time, and call-stack bounds.
- Existing `jsDOMBridge` is document-bound and caches JavaScript wrappers; its lifecycle must match the retained runtime.
- Existing `Page.Navigate` publishes `Document` and invokes OnLoad after supported classic scripts; the refactor must preserve this ordering.

### Stage 776.1 progress record

- Added Page-owned `jsRuntime` and `jsBridge` fields.
- Refactored `executeDocumentScripts` to return a candidate runtime/bridge and to initialize a realm even when the document has no executable classic scripts.
- `Navigate` publishes the candidate runtime and bridge together with the new Document only after script execution succeeds; failed script execution retains the previous committed Document/runtime/bridge.
- Rebound the document mutation callback after the navigation-time coalescing window so future mutations on the active document can be delivered to OnChange (required for the Eval integration stage).
- Added `TestPageJavaScriptRuntimeLifecycle` in root `page_test.go` for runtime reset, script-free initialization, bridge/document pairing, and failed-navigation preservation.
- Commits: `7883d34fdac16d3530a56755e5f77c3aaf8f9ba5`, `75da5a7634a81e93c2688b050c7264b0ff5fb444`, `1250f69602dd810472e52d2977943b90f625f3c8`, `1c7868e151f8fd2280794f37f1e1d0985369806d`.
- Latest exact-head Actions run: [50553567599](https://github.com/jilieryuyi/go-headless/actions/runs/50553567599) — queued; no local Go execution was available through the repository connector.
