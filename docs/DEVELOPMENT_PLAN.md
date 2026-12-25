# Go-Headless Development Plan

> This is the chronological execution ledger. Product scope and subsystem architecture remain defined by [Browser Architecture Roadmap](browser-architecture-roadmap.md); module contracts are described in [Architecture](architecture.md).

## Project objective

Deliver a modular, pure-Go headless browser with deterministic browser/context/page/frame lifecycles, bounded navigation and resource loading, an observable DOM/JavaScript/style/layout/render pipeline, practical automation APIs, and explicit compatibility/security limits.

## Status conventions

- `TODO`: not started.
- `IN_PROGRESS`: implementation is underway.
- `COMPLETED`: implementation and required local validation are complete.
- `BLOCKED`: cannot proceed without an external dependency or decision.
- `DEFERRED`: intentionally postponed with a recorded reason.

Progress is based on observable behavior and tests, not commit or stage counts. CI results are excluded from all decisions.

## Current baseline

- Main branch already contains Browser/BrowserContext ownership, per-context cookie/local-storage state, per-page session storage, Page navigation sequencing, a Frame tree, isolated child-frame documents, child-frame HTTP(S) navigation, and bounded resource loading.
- Child frames load stylesheets, recursive CSS imports, images and CSS background images; isolated parser-script runtime sessions execute inline/external parser-blocking classic scripts, external classic defer scripts in document order, and bounded external classic async fetches in fetch-completion order. Child DOMContentLoaded follows the defer queue without waiting for outstanding async scripts; frame load waits for async settlement and commit. The user has reported `go test ./... -json -timeout=300s` passing after the latest fixes.
- The engine has a bounded HTML/DOM, classic-script, CSS, block/inline geometry, display-list, raster, PNG/JPEG screenshot and initial automation path. It is not a standards-complete browser or a hardened security sandbox.
- The user reported `go test ./... -json -timeout=300s` passing at the start of the current increment. This is user-reported pre-change validation only; child-frame async changes in the current increment have not been executed locally in this editing session.

## Delivery plan

### P0 — Framework, lifecycle and frame ownership

| ID | Task | Status | Acceptance / evidence |
|---|---|---|---|
| P0-01 | Browser and BrowserContext lifecycle, page ownership and isolated context state | COMPLETED | Browser/context/page lifecycle and isolation regressions in existing browser/page test modules. |
| P0-02 | Stable main Frame, navigation controller, frame tree and iframe association | COMPLETED | Frame ownership and navigation regressions in existing page tests. |
| P0-03 | Child Frame initial about:blank state, detach/retirement and independent HTTP(S) navigation | COMPLETED | Child-frame lifecycle, cancellation, attached-frame commit and navigation coverage in existing page tests. |
| P0-04 | Child-frame bounded subresources and independent parser-script execution | COMPLETED | Child-frame external and inline stylesheets/imports/images and isolated parser-blocking classic scripts are implemented. Inline `<style>` blocks without `media` are processed by default; explicit media conditions remain viewport-filtered. Cancellation, detached-child and ancestor-replacement regressions are covered. The user reports `go test ./... -json -timeout=300s` passing after the default-media correction. |
| P0-05 | Child-frame async/defer classic-script scheduling and frame lifecycle event ordering | COMPLETED | Parser-blocking and external defer scripts run in document order; external async fetches use the bounded concurrent fetcher and are executed serially in completion order. Async completions are pumped while defer resources load; DOMContentLoaded follows defer but precedes waiting for remaining async work; load waits for async settlement and commit. Regression coverage in page_test.go now exercises async-before-defer completion, DOMContentLoaded-before-async settlement, async HTTP error dispatch, and observer-triggered cancellation. Follow-up fixes from user-reported failures: `parserScriptExecutionSession.Execute` validates classic script kind independently of Defer/Async scheduling (commit 9222924); child candidate commit occurs after parser-blocking/defer execution but before DOMContentLoaded; parser-blocking external script transport failures abort the candidate while HTTP-status element errors remain recoverable. Existing `page_test.go` regressions cover Page.Close/removal during DOMContentLoaded and ancestor replacement transport failure. When request observers are registered, outstanding async fetch responses are settled and callbacks delivered before candidate commit (while Async script execution remains after DOMContentLoaded), so synchronous observer cancellation preserves the prior Document; without observers, async fetches remain non-blocking for candidate commit. After commit, superseding navigation cancellation retires the committed candidate rather than failing its completed navigation. Commits dfca7e1, c5c7d26, 38fc091 and 22f4b79 contain these changes. The user subsequently reported the full `go test ./... -json -timeout=300s` suite passing; P0-05 is validated. |
| P0-06 | Race/cancellation audit across child navigation, script execution, detach and Page.Close | COMPLETED | Existing `page_test.go` covers child navigation supersession, nested-frame cancellation, Runtime retirement, commit-boundary races, detach during DOMContentLoaded, Page.Close during parser-script execution, and the combined outstanding-async-fetch + DOMContentLoaded + iframe-detach case. `TestChildFrameDetachCancelsOutstandingAsyncClassicScriptFetch` blocks the async script handler on its request context, waits for DOMContentLoaded to enter, detaches the iframe, then asserts request cancellation, navigation termination, detached state, and suppression of load/async side effects. The user reports `go test ./... -json -timeout=300s` passing after the change. |

### P1 — Navigation and resource foundation

| ID | Task | Status | Acceptance / evidence |
|---|---|---|---|
| P1-01 | Central bounded resource loader for navigation and currently supported resource types | COMPLETED | Existing resource loader and navigation pipeline integration tests. |
| P1-02 | Child-frame request observer and resource/error snapshots | COMPLETED | Child resource responses and errors are exposed through the existing frame/page contracts. |
| P1-03 | Resource cache, priority scheduling, font/media/module graph loading | TODO | Only implement after a concrete end-to-end consumer and resource-budget contract are selected. |
| P1-04 | Reload/stop/history and richer navigation lifecycle | IN_PROGRESS | Stop, Reload and bounded session history are implemented. The latest full-suite run exposed a Fragment regression: the navigation entry point parsed absolute URLs with `url.ParseRequestURI`, which does not preserve browser fragment intent consistently. Switched to `url.Parse` while retaining explicit absolute HTTP(S) and host validation. Fragment Document/Runtime preservation and pending-candidate cancellation must be revalidated before closing this item again. |

### P2 — DOM and browser host environment

| ID | Task | Status | Acceptance / evidence |
|---|---|---|---|
| P2-01 | Engine-owned Node contract and coherent DOM mutation semantics | IN_PROGRESS | Parent/child insertion, reparenting, cycle rejection, replacement, removal and connected-tree mutation notification are implemented. Fixed `Element.SetInnerHTML` to always install newly parsed child nodes even when serialization is byte-for-byte equivalent; added `TestElementSetInnerHTMLReplacesEquivalentSerializedChildren` to verify old-node detachment, replacement identity and exactly one document mutation notification. Continue auditing detached-node ownership, cross-document adoption policy, and mutation behavior for text/attribute changes. |
| P2-02 | DOM event propagation and form-control behavior | TODO | Capture/target/bubble ordering, cancellation and supported form-control interaction tested end to end. |
| P2-03 | Broader Web IDL conversions and host exception behavior | TODO | Shared conversion/error rules exercised across Window/Document/Element bindings. |

### P3 — JavaScript scheduling and realms

| ID | Task | Status | Acceptance / evidence |
|---|---|---|---|
| P3-01 | Complete frame-local classic async/defer scheduling (shared with P0-05) | COMPLETED | Parser-blocking/defer order, async completion order, async HTTP failure dispatch, aggregate budgets, observer cancellation and lifecycle ordering are implemented and the full suite was user-reported passing. Additional detach/Close race coverage remains under P0-06. |
| P3-02 | Task/microtask checkpoints, timers and rejection lifecycle | TODO | Deterministic scheduler tests; no reliance on wall-clock sleeps. |
| P3-03 | Module script graph | DEFERRED | Requires a defined module loader, origin policy and graph budget. |

### P4–P10 — Follow-on product milestones

| Milestone | Priority | Current state | Next acceptance focus |
|---|---|---|---|
| P4 CSS | Normal | Bounded parser/selector/cascade/media subset | WPT-derived parser, selector and computed-value fixtures. |
| P5 Layout | Normal | Block flow and measured inline subset | Reference geometry corpus, then positioning/flex/grid in coherent slices. |
| P6 Rendering | Normal | Bounded display list, raster and screenshots | Representative visual corpus, font fallback and paint invalidation. |
| P7 Browser APIs/storage | Normal | Initial context storage and DOM bridge | Events, URL/History, Fetch and storage Web API integration. |
| P8 Security/isolation | High before untrusted-content claims | Early; not hardened | Origin model, redirect/DNS destination validation, CORS/CSP and adversarial local-server tests. |
| P9 Automation | Normal | Initial wait/click/fill/Eval/screenshot APIs | Reliable locator/action model, keyboard/pointer fidelity and tracing. |
| P10 Compatibility/release | Final gate | Not established | WPT-derived support profile, fuzz/race/resource stress and documented release criteria. |

## Working rules

1. Work directly on `main`; never use CI results as a development signal.
2. Before each increment, reread this ledger and the relevant architecture/roadmap sections.
3. Prefer vertical slices with a production behavior change and integration regression.
4. Keep tests grouped by module; extend existing test files unless a genuinely separate package or lifecycle justifies a new file.
5. Bound input, memory, recursion and execution; honor cancellation and deterministic shutdown.
6. Update this ledger when implementation or verification status changes. Distinguish user-reported validation from commands executed in the current environment.
7. Commit only verified, task-related changes with a descriptive message.

## Immediate next action

P0-04 through P0-06 and P3-01 are implemented; the user reports `go test ./... -json -timeout=300s` passing. P1-04 Stop and Reload remain implemented, but Fragment History is reopened after the latest test run exposed fragment parsing failures. Navigation now uses `url.Parse` to preserve fragments; rerun both Fragment regressions and all history tests before closing P1-04 again. The concurrent Runtime owner cancellation test also had a test-side synchronization race: its cancellation goroutine is now joined before asserting `ctx.Err()`. P2-01 remains active; `SetInnerHTML` replacement semantics have a new regression test but are not yet validated. P2-01 is active: `SetInnerHTML` now follows replacement-node semantics even when serialized markup is unchanged, with a regression for identity, detachment and notification. Next audit the public DOM tree mutation contract for ownership consistency, detached-node behavior and mutation notification; add focused coverage in `document_test.go`. Run focused DOM tests and `go test ./... -json -timeout=300s` before closing P2-01. Keep resource cache/priority/font/media/module work deferred until there is a concrete consumer.
