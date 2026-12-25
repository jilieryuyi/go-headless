# Stage 967 — Page loading pipeline foundation

## Goal

Establish a page-owned loading pipeline before expanding individual browser features. Navigation, HTML parsing, resource discovery, fetching, CSS processing, script scheduling/execution, style calculation, layout, and eventual painting must be separate stages with explicit inputs, outputs, ownership, cancellation, and failure behavior.

This stage is an architectural foundation, not a claim of full browser conformance. Existing behavior must remain compatible while the pipeline is introduced incrementally.

## Current baseline

- `Page.Navigate` currently owns URL validation, request construction, HTTP fetch and bounded buffering, request callbacks, HTML parsing, candidate JavaScript runtime creation, classic script execution, and atomic document/runtime commit.
- External classic scripts are fetched by the current script path and executed after the whole HTML document has been parsed. Parser-blocking, `async`, `defer`, and module semantics are not implemented.
- CSS computation currently collects embedded `<style>` rules and inline `style` attributes. External `<link rel="stylesheet">` resources are not loaded.
- The page has a navigation generation/cancellation guard and commits a candidate document/runtime only after script execution succeeds. Preserve this transactional behavior.

## Target pipeline

```text
Browser
  └─ Page / BrowsingContext
       └─ Navigation (generation + context + candidate state)
            1. Validate URL and create navigation request
            2. Fetch and bound the main response
            3. Parse HTML into candidate DOM
            4. Discover resource references from DOM
            5. Resolve and schedule resource requests
                 ├─ Stylesheet -> fetch -> CSS parse -> stylesheet model
                 ├─ Classic script -> fetch -> script queue -> JS executor hook
                 ├─ Image / font / media -> typed resource result (initially no-op)
                 └─ Unsupported resource -> explicit unsupported/ignored result
            6. Coordinate DOM, stylesheet and script lifecycle
            7. Compute styles -> layout
            8. Commit candidate page state
            9. Dispatch lifecycle notifications
           10. [future] display list -> paint -> encode
```

## Contracts and invariants

- A navigation owns its candidate DOM, resource set, script queue, and cancellation context. A failed or superseded candidate must not mutate the currently committed page.
- A page owns its active document, runtime, stylesheets, and resource metadata. A new successful navigation replaces these together.
- Every resource has a stable request URL, resolved URL, resource kind, initiator, discovery order, fetch state, response metadata, and bounded body/error result.
- Resource fetching is centralized. Navigation HTML, stylesheets, scripts, images, and future fonts must share request policy, redirect handling, request observation, cancellation, byte limits, and URL/security checks.
- Resource discovery is separate from resource fetching; fetching is separate from parsing/decoding; parsing is separate from application to DOM/style/runtime state.
- CSS parsing must consume a stylesheet resource result and produce a stylesheet model. It must not perform network I/O.
- Script scheduling must produce an ordered execution plan. Script execution is behind a page-owned executor/runtime interface; resource discovery and download must not depend on Goja-specific types.
- The initial JavaScript executor may preserve current supported behavior. The interface must allow parser-blocking, deferred, async, and module policies to be added without rewriting navigation or the network layer.
- All queues and resource bodies are bounded. Context cancellation and navigation-generation checks apply between stages and before commit.
- Keep tests for each module together in existing test files where practical; do not create a new test file for every resource kind.

## Incremental implementation plan

### 967.1 — Pipeline contracts and candidate state
- Define navigation phase/state and typed resource metadata/result contracts.
- Separate the navigation candidate from committed Page state.
- Define narrow interfaces for resource fetching, resource discovery, stylesheet processing, and script execution.
- Preserve the existing public API and current script behavior.
- Add transition, cancellation, supersession, and failed-candidate tests in existing page tests.

### 967.2 — Central resource loader
- Route main-document and external-script requests through one bounded loader.
- Centralize request callbacks and response snapshots.
- Add URL resolution against the final response URL, redirect-aware metadata, per-resource byte limits, and total navigation resource budget.
- Add request deduplication only where semantics permit; do not deduplicate classic script executions.

### 967.3 — Resource discovery and stylesheet loading
- Discover `link[rel~="stylesheet"]`, classic script elements, and image references from the parsed DOM in document order.
- Fetch external stylesheets and parse them through the existing CSS parser.
- Keep stylesheet source order and base URL metadata.
- Add same-origin-independent tests for relative URLs, redirects, failures, MIME/rel filtering, and cascade order. Security policy must be explicit and configurable before untrusted network use.

### 967.4 — Script scheduling boundary
- Introduce an executor interface and script execution records.
- Preserve current classic-script behavior as the first implementation.
- Add scheduling metadata for parser-inserted, async, defer, and module scripts, initially reporting unsupported modes rather than silently pretending to implement them.
- Later implement parser-time execution, defer ordering, async completion, modules, and event-loop jobs as separate increments.

### 967.5 — Page lifecycle coordination
- Define and test the intended milestones: navigation response, DOM parsed, resources settled, DOMContentLoaded, load, and navigation committed.
- Keep the existing `OnLoad` contract stable until a deliberate public API change is documented.
- Dispatch callbacks outside page/runtime locks and guard callbacks against stale navigation generations.

### 967.6 — Style/layout integration
- Bind fetched stylesheet models to the candidate document.
- Make style computation consume the candidate's complete stylesheet list rather than walking only embedded style tags.
- Recompute styles/layout after relevant DOM/resource changes in later stages.

### 967.7 — Paint and output
- Add display-list and paint interfaces only after DOM, resource, style, and layout stages have stable contracts.
- Implement deterministic software rasterization and output encoding behind those interfaces.

## Acceptance criteria

- Existing public navigation, DOM, CSS subset, and Eval behavior remains intact.
- The current active page remains unchanged after any pre-commit failure or superseded navigation.
- All network resources use a shared bounded/cancellable loading path.
- Resource discovery and script execution are independently testable.
- JavaScript execution is replaceable behind an interface and is not embedded in the network/resource loader.
- External stylesheet URLs are resolved against the final document URL and preserve document order.
- Unsupported script modes are explicit and observable.
- `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` pass on Linux, macOS, and Windows for the exact commit before this stage is marked complete.

## Out of scope for this stage

Full HTML parser-time script execution, async/defer scheduling, module graph loading, timers/event loop, complete CSSOM, image decoding, font shaping, layout conformance, rasterization, browser security sandboxing, and full browser automation. These follow after the pipeline contracts are stable.


## Implementation progress — initial skeleton landed

### Completed in code (not yet CI-verified)

- Added `page_pipeline.go` with navigation phase types, monotonic phase tracking, typed resource kinds/requests/responses, aggregate navigation byte budgeting, and the `ResourceFetcher` contract.
- Added the initial `HTTPResourceLoader`. It applies request headers and User-Agent, follows the configured client's redirect policy, records the final URL and response metadata, enforces per-resource and aggregate body limits, and checks context cancellation while reading.
- Added document-order resource discovery for stylesheet links, external classic/module scripts, images, inline scripts, and script type / async / defer metadata. Discovery performs no I/O and does not mutate the DOM.
- Added the `StylesheetProcessor` and `ScriptExecutor` interfaces as explicit extension points. The existing CSS parser now parses embedded and external stylesheet rules during navigation, stores parsed rules on the candidate document, and performs no I/O. Each classic script dispatches through `ScriptExecutor` with an opaque realm handle; Goja remains the default adapter.
- Preserved per-script DOM order, source URL, inline/external state, and async/defer metadata in the executor record. The candidate retains the execution records and fetched script resources.
- Added a page-owned navigation candidate with its own context/cancel handle, resource budget, candidate document, final URL, discovered resources, fetched resource snapshots, parsed stylesheet models, and ordered script execution records.
- Routed the main HTML navigation fetch through the shared `ResourceFetcher` implementation while retaining the existing 16 MiB document cap, request-observer callback behavior, redirect-final URL, and transactional page commit.
- Fetches discovered image resources with the shared navigation budget, retains successful image bytes in the committed page resource set, and exposes non-fatal subresource errors through `Page.ResourceErrors()`.
- Added colocated pipeline tests for phase transitions, document-order discovery, script metadata and executor dispatch, redirect handling, resource/aggregate limits, cancellation, candidate cancellation, parse-during-navigation stylesheet integration, stylesheet cascade, image retention, and transactional failure.

### Still incomplete

- External stylesheets, recursive CSS imports, and external classic scripts are now fetched through the navigation candidate's shared resource loader and aggregate byte budget.
- CSS parser integration covers external and embedded style rules in DOM order; media matching, disabled/alternate stylesheet semantics, and CSS `@import` fetching remain incomplete.
- Goja remains the default script engine and page `Eval` still uses the Goja realm directly. The `ScriptExecutor` boundary is now active for per-script execution, but alternate-engine realm ownership and lifecycle integration are not yet complete.
- Parser-blocking timing, async/defer scheduling, module graph fetching/evaluation, DOMContentLoaded, and full load-event sequencing remain future increments.
- Images are now fetched through the shared loader and retained with the committed page resources. Image decoding, responsive `srcset` selection, CSS `url()` resources, fonts, and media decoding remain future work.
- Navigation now records the resource-loading and style-computation phases when external stylesheets are present; image/font loading and broader lifecycle coordination remain future work.

### Validation

- Added tests in `page_pipeline_test.go`; they have not yet been executed in this environment.
- The repository's GitHub Actions result for the exact current head must be checked before marking this skeleton as verified.
- Do not mark Stage 967 complete until Linux, macOS, and Windows test/vet runs pass on the same commit.


## Progress update — resource budget concurrency regression

- [x] Exercise concurrent reservations against one navigation-wide resource budget.
- [x] Assert that exactly the configured byte limit can be reserved under contention.
- [x] Assert rejected reservations do not increase the consumed-byte count.
- [x] Keep the regression in the existing `page_pipeline_test.go` module test file.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.

Test commit: `d0c4d56590431e283e14014deca675486eb53e7e`.


## Progress update — external classic scripts use the shared loader

- [x] Pass the navigation-owned aggregate `ResourceBudget` into the script preparation stage.
- [x] Route external classic-script downloads through the page pipeline's `ResourceFetcher` instead of issuing a separate direct HTTP request.
- [x] Apply the shared per-resource limit and navigation-wide aggregate byte budget to script bodies.
- [x] Preserve redirect-final script URLs, response status validation, and `OnRequest` response snapshots.
- [x] Add an end-to-end unit regression in the existing `page_pipeline_test.go` proving successful script bytes are charged to the shared budget and over-budget fetches fail.
- [ ] Confirm exact-head CI on Linux, macOS, and Windows; queued runs remain pending.
- [ ] Continue with stylesheet fetch/parse/cascade integration.

Implementation commits: `74a4cd7f73126e42b3a4f90ec19ac446ab7ab4d9`, `fbf413aac68d383f70ef5fc24f29297c79b16c30`.
Regression commit: `5a8627380707774219889da72aa6276fb4749222`.


## Progress update — external stylesheet loading and cascade

- [x] Preserve the owning link node during stylesheet discovery so fetched CSS can be associated with its original document position.
- [x] Add a local `cssStylesheetProcessor` adapter around the existing parser; parsing remains free of network I/O.
- [x] Fetch external stylesheets through the shared `ResourceFetcher`, per-resource limit, and navigation-wide byte budget.
- [x] Preserve redirect-final stylesheet URLs and `OnRequest` response snapshots.
- [x] Attach parsed stylesheet source to the candidate document and merge its rules at the corresponding link node during CSS rule collection, preserving interleaving with embedded `<style>` elements.
- [x] Keep stylesheet loading inside the uncommitted navigation candidate; a fetch or HTTP-status failure aborts the candidate and leaves the active document unchanged.
- [x] Add colocated regressions for relative URL resolution, redirect handling, request observation, external rule application, cascade order, failed stylesheet navigation, and aggregate HTML+CSS byte-budget enforcement.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- [ ] Extend stylesheet semantics for media matching, disabled/alternate stylesheets, and CSS `@import` only after the basic pipeline is verified.

Implementation commits: `54b2fb6a45eb7b4050c8bc81cbc4b4636c5be155`, `04f34bddfb7b71c3456ebcacf505ba51e8607a72`, `5483cebc476f5c9f4f2030d7fc72f447d4ef6bbf`, `15348bdd2b23a34f615e95c10d560b7ef7d66da9`, `99b213b68213418b12555adb1809e3571c535ec8`.
Regression commits: `4bcef264a4b233b01c6f54ea1577fc5a174728ec`, `53bea3a2539881856d90cda091caa4315720c0a1`.


- [x] Verify an external stylesheet cannot exceed the shared navigation-wide byte budget after the main HTML body has already consumed part of it.
- [ ] Await workflow run `50722517160` for commit `914757ef4ff817ac47ff6b50a3ffe98473c7a26f`; all three platform jobs were queued at the last check.


## Progress update — basic stylesheet activation filtering

- [x] Ignore stylesheet links marked `disabled`.
- [x] Ignore alternate stylesheet links until the browser exposes a selected style set.
- [x] Match basic `all` and `screen` media types and comma-separated alternatives; do not apply print-only or unrecognized feature-query conditions without viewport evaluation.
- [x] Add a focused regression to the existing `page_pipeline_test.go` covering enabled, disabled, alternate, print, screen, mixed media links, and unsupported viewport feature queries.
- [ ] Add viewport-aware media feature evaluation and CSS `@import` loading with cycle/depth protection.
- [ ] Run tests, race, vet, CGO-disabled build, and exact-head cross-platform CI.

Implementation commit: `e59c9a1c1068f1777d7b184f6daaa58ad92fb4c7`.
Regression commit: `5b3010c3148281561800a0ac8d55f6b4ac40c216`.


## Progress update — script executor boundary activated

- [x] Add an opaque realm handle to `ScriptExecution` so pipeline contracts do not import Goja types.
- [x] Install the existing Goja implementation as the default `ScriptExecutor` adapter.
- [x] Dispatch each supported classic script through the configured executor.
- [x] Preserve script source URL, inline/external status, DOM order, and async/defer scheduling metadata in the execution record.
- [x] Add a regression proving a configured executor receives the candidate document, source, metadata, and realm handle.
- [ ] Move page `Eval` and realm ownership behind the same engine-neutral realm interface.
- [ ] Implement parser-time, async/defer, and module execution semantics after the navigation contract is stable.



## Progress update — CSS import prelude parsing

- [x] Extend `StylesheetModel` with structured top-level CSS import metadata.
- [x] Parse quoted-string and `url(...)` import forms, retaining media qualifiers.
- [x] Stop import discovery at the first non-prelude statement; late imports are not treated as fetch candidates.
- [x] Keep the processor network-free and add a colocated parser regression.
- [ ] Implement recursive import fetching against each stylesheet's final URL, with media filtering, cycle/depth/count protection, cancellation, and shared navigation-budget accounting.

Implementation commit: `88e1ce2b4115e973bb425ac8f00fdbfdc7a2d08e`.
Regression commit: `b842935331c496b125befbf83e1e65861a024113`.


## Progress update — recursive CSS import loading

- [x] Resolve top-level imports relative to the stylesheet's redirect-final URL.
- [x] Fetch applicable imports recursively through the page pipeline's shared ResourceFetcher and navigation-wide ResourceBudget.
- [x] Expand imported source before the containing stylesheet to preserve cascade order.
- [x] Suppress cycles and enforce a maximum nesting depth of 16 and 128 imports per stylesheet tree.
- [x] Preserve request notifications and fail the uncommitted candidate on import fetch/status/parse errors.
- [x] Add an end-to-end regression for nested relative imports, imported declarations, and a cyclic reference.
- [ ] Add explicit shared-budget, HTTP failure, cancellation, and limit-boundary tests; validate exact-head CI and race/vet/CGO-disabled builds.

Implementation commit: `50e6b2c7c4c71de2a00c220b60490d1803d937bc`.
Regression commits: `13894ee7c147d5a59b7afca55f46d44d94c7b02e`, `abbda662d7df2971d977555d1d970665c12adc94`.


## Progress update — imported CSS aggregate budget regression

- [x] Add a colocated navigation test where HTML and parent CSS consume most of the aggregate byte budget and the imported stylesheet exceeds the remainder.
- [x] Verify failed import loading does not commit the candidate document.
- [ ] Add explicit import HTTP failure/cancellation/depth/count boundary tests and validate exact-head CI.

Regression commit: `4bbf5a1e2fa49e7f7d34c9053c45e22aeef08d6b`.


## Progress update — CSS import redirect and duplicate-reference coverage

- [x] Verify a redirected imported stylesheet resolves its nested relative import against the redirect-final URL.
- [x] Verify repeated imports reuse fetched bytes while preserving each import occurrence's cascade position.
- [x] Verify a cycle that returns to the redirect-final URL is stopped without another network request.

Regression commit: `656f3696775c2f683bf4115fb9fa7a16aefa76b3`.


## Progress update — CSS import failure and safety-limit coverage

- [x] Verify HTTP failures in imported CSS abort navigation and preserve the previously committed document.
- [x] Verify caller cancellation while a CSS import request is pending aborts the candidate.
- [x] Verify the recursive nesting cap is enforced.
- [x] Verify the per-tree import-count cap is enforced.
- [ ] Verify exact-head cross-platform CI; then run race, vet, and CGO-disabled checks.

Regression commit: `c16d72894823a9ab889285d670a4052f9c505ee8`.


## Progress update — image resource loading skeleton

- [x] Fetch discovered `img[src]` resources through the shared resource loader and navigation budget.
- [x] Retain successful image responses alongside document, stylesheet, import, and script resources on the committed page.
- [x] Keep individual image HTTP/fetch failures non-fatal to document commit and expose them through `Page.ResourceErrors()`.
- [x] Add an integration test covering successful image retention and a missing image.
- [ ] Add responsive image selection, CSS `url()` discovery, decoding, and paint integration in later stages.


## Progress update — stylesheet media-type modifiers

- [x] Parse the supported `only` and `not` media-type modifiers.
- [x] Match comma-separated media lists when at least one supported clause applies.
- [x] Keep feature-query clauses inactive until viewport-aware evaluation exists.
- [x] Add regression cases for `only screen`, `not print`, `not screen`, `not all`, media lists, and feature queries.
- [ ] Implement viewport-aware feature-query evaluation as a separate follow-up.

Implementation commit: `1d17ea08f9204ad2a31f17f0a84917655ddab64d`.
Test commit: `5c5d469afe4dbae13807d861ada788e66571cb0f`.


## Progress update — viewport-aware CSS media evaluation

- [x] Feed the configured `RenderConfig` viewport into linked stylesheet discovery.
- [x] Evaluate width/height bounds, exact dimensions, orientation, and aspect ratios.
- [x] Reuse the evaluator for CSS `@import` media conditions.
- [x] Keep unsupported features fail-closed rather than assuming a match.
- [x] Cover helper behavior, resource discovery, and end-to-end import selection.
- [ ] Broaden media query grammar/features and verify the exact-head CI results.

Implementation commits: `cb1b2a0fd1b8d9a833244a9764d718f20368b818`, `e86c754a8ee47f92a51496f50b2ddb8e2355f37d`.
Test commits: `37cf57e03ac3861c5f2f503111ac85ca1c089732`, `e279c525c410b2a4f9494b8a10981b8164422420`.


## Progress update — CSS media range syntax and units

- [x] Implement feature-first and value-first viewport range comparisons.
- [x] Implement chained range expressions.
- [x] Convert CSS absolute lengths and em/rem to CSS reference pixels.
- [x] Fail closed for unsupported units, malformed values, and negative lengths.
- [x] Add table-driven regressions for operators, chained ranges, and unit conversion.
- [ ] Validate formatting and test suites; confirm cross-platform CI on the latest main head.

Implementation commits: `86506246cf2e25d7ddc08025abc9779a4665e76c`, `077c7d685a5c0b52c4de1fd5951ad8b33be7ef96`.
Test commit: `4d482b4cab3bfe44b861de166bc5373dd913fe1c`.


## Progress update — media-query range hardening

- [x] Cover value-first and feature-first comparisons, including reversed and chained ranges.
- [x] Reject non-finite `NaN`/`Inf` lengths and ratio components.
- [x] Add regression cases for malformed numeric values and out-of-range comparisons.
- [ ] Confirm CI and execute full test/race/vet/CGO-disabled validation on the final head.

Hardening commits: `292d5bf99b104238208cb2cff9b2d203a48d69b5`, `7704ea8d3b3dab452e866ccc8a39ac4bb04b3251`.


## Progress update — aspect-ratio precision

- [x] Use tolerance-based comparison for decimal aspect ratios to avoid brittle floating-point equality.
- [x] Add decimal ratio and max-ratio boundary tests.
- [ ] Verify formatting, full Go test suites, and all supported CI platforms once runners are available.

Implementation: `a2d48f857b659b5af21990886833dfa3d5457576`.
Tests: `8acb11fac04adec424785615648dbcb19f12ac7b`.


## Progress update — media query whitespace parsing

- [x] Recognize top-level `and` operators with flexible CSS whitespace.
- [x] Ignore conjunction-like text inside parenthesized feature expressions.
- [x] Cover repeated spaces, tabs, multiple features, and negative compound matches.
- [ ] Confirm final-head CI and complete Go validation.

Implementation: `8e3a2d2fd8ca6068148079a5fb4a0919e4e3b0fd`.
Tests: `28dad3280fa6b06bc4ced89de031d7c26c1b4efa`.


## Progress update — CSS parsing is part of navigation

- [x] Parse embedded `style` blocks through `StylesheetProcessor` before script preparation.
- [x] Parse downloaded external stylesheets and expanded imports before candidate commit.
- [x] Store parsed rule models on the candidate `Document` and reuse them during computed-style cascade collection.
- [x] Preserve document-order cascade interleaving between parsed external links and embedded style blocks.
- [x] Add a regression asserting both embedded and external stylesheets have parsed rule models immediately after navigation.
- [ ] Expand CSSOM mutation and incremental style invalidation in later stages.


## Progress update — bounded concurrent independent image loading (2026-12-21)

- [x] Add a reusable resource batch fetch helper with a fixed worker ceiling.
- [x] Enable parallel fetching only when the configured fetcher explicitly implements `ConcurrentResourceFetcher` and advertises concurrency support; preserve sequential behavior for other implementations.
- [x] Fetch independent image requests in parallel while retaining deterministic discovery-order result processing, page resource ordering, and request observer callback ordering.
- [x] Share the navigation-wide `ResourceBudget` across workers; its reservation logic remains the aggregate byte-limit authority.
- [x] Preserve non-fatal per-image errors and navigation cancellation semantics.
- [x] Add colocated tests for bounded concurrency, result ordering, sequential fallback, and already-canceled contexts.
- [ ] Validate full navigation behavior and exact-head Linux/macOS/Windows CI; no stage is marked verified until checks pass.


## Progress update — async script completion handoff (2026-12-21)

- [x] Route concurrent external classic-script fetch results through the matching page Runtime owner's host-completion queue.
- [x] Keep all resource fetch I/O on host workers; only immutable Go-owned snapshots cross the completion boundary.
- [x] Preserve actual fetch-completion ordering while keeping resource commit, request notifications, and script scheduling on the navigation/owner path.
- [x] Surface stale/closed owner and full completion queue errors to navigation instead of silently dropping successful fetches.
- [x] Add regression coverage for end-to-end async script execution order and owner shutdown during fetch.
- [ ] Validate with focused tests, race detector, vet, and exact-head multi-platform CI.


## Progress update — document lifecycle event skeleton (2026-12-21)

- [x] Add `Document.readyState` with initial `loading` state.
- [x] Transition to `readyState=interactive` and dispatch document `readystatechange` before defer scripts; dispatch `DOMContentLoaded` after defer scripts.
- [x] Dispatch window `readystatechange` and `load` after successful candidate commit, with `readyState=complete`.
- [x] Keep lifecycle listener execution on the page Runtime owner and drain microtasks before advancing.
- [x] Add regression coverage for the expected lifecycle event sequence.
- [ ] Validate exact browser ordering against parser checkpoints, async scripts, and resource load semantics.


## Progress update — async scripts no longer gate DOMContentLoaded (2026-12-21)

- [x] Process completed async fetches at safe Runtime-owner boundaries while parser-blocking and defer scripts progress.
- [x] Transition to `interactive`, execute defer scripts in order, then dispatch `DOMContentLoaded` without awaiting slower async scripts.
- [x] Keep pending async scripts as a prerequisite for navigation commit/window `load`.
- [x] Apply the same lifecycle separation to sequential non-concurrent fetchers.
- [x] Add concurrent and sequential regression tests.
- [ ] Validate exact scheduling under completion races and script/network failures.

- [ ] Remaining timing limitation: parser-blocking and defer external-script fetches are still synchronous on the navigation scheduler, so a ready async script is applied at the next safe boundary after that fetch returns rather than during the wait.
