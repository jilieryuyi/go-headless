# Browser Architecture Roadmap

> Product direction: build a modular, pure-Go, headless browser engine. Prioritize the complete browser framework and end-to-end subsystem contracts before deep standards compatibility. This roadmap is the product-level source of truth; `DEVELOPMENT_PLAN.md` remains the chronological stage ledger.

## Product definition and completion gates

A usable browser framework must own the full lifecycle from browser creation through context/page creation, navigation, resource loading, DOM construction, script execution, style computation, layout, painting, raster output, automation, and deterministic shutdown. It must expose stable Go APIs, isolate independent browsing contexts, bound resource consumption, honor cancellation, and report unsupported web-platform behavior explicitly.

"Complete browser" is a long-term compatibility target, not a claim that every WHATWG/W3C feature can be implemented in one release. Each subsystem advances through three gates: (1) framework contract and lifecycle, (2) coherent end-to-end minimum implementation, (3) standards depth and compatibility tests.

## Current implementation inventory (main branch audit, 2026-12-24)

| Subsystem | Existing implementation | Main architectural gaps | Status |
|---|---|---|---|
| Browser runtime | `Browser`, options, shared HTTP transport, page registry, `BrowserContext` ownership and deterministic close; per-context HTTP client/cookie jar; context origin-keyed local storage; per-page session storage | Permissions, complete context policy/service registry, broader lifecycle contract | Framework foundation in progress |
| Page / navigation | Page lifecycle, HTTP(S), cancellation/supersession, candidate commit, callbacks, stable main-frame handle, per-Page navigation controller, Frame parent/child tree, active-document mutation synchronization, isolated initial about:blank Document/URL per child Frame, child HTTP(S) navigation with per-frame sequence/cancellation and detach-safe commit; child stylesheets/imports/images/background images; child-frame parser-blocking, async and defer classic-script fetch/execution; frame-local Runtime realms and DOMContentLoaded/load lifecycle; per-frame resource/error snapshots and request-observer delivery; bounded passive audio/video/text-track discovery and loading with redirect/error diagnostics | module-script graph/execution, font loading, origin/security policy, history and broader browser lifecycle compatibility | Partial foundation |
| Network / resources | bounded HTTP resource loader, redirects, cancellation, response snapshots, per-resource/navigation byte budgets, document/stylesheets/CSS imports/classic scripts/images, passive audio/video and associated text tracks, URL-specific passive HTTP/transport diagnostics | cache, complete request policy/priorities, font loading, module-script graph loading, service workers | Partial |
| HTML / DOM | HTML5 parser, Document/Element, traversal, mutations, selectors; EventTarget listener registration and capture/target/bubble propagation in the JavaScript host bridge | Engine-owned Node API, broader DOM APIs, forms, ranges, observers and shadow DOM | Partial |
| JavaScript | embedded pure-Go ECMAScript runtime, persistent page realm, Eval, initial DOM bridge | standards-complete host environment, event loop integration, modules, workers and timers | Partial |
| CSS | parser, selector matching, cascade, media subset, computed style | complete syntax/recovery, selector breadth, CSSOM, custom properties, cascade layers and values | Partial |
| Layout | block flow, box model, margin collapse/BFC work, measured inline fragments | complete inline formatting, positioning, flex, grid, tables, fragmentation and intrinsic sizing | Partial |
| Paint / raster | display list, backgrounds/borders/text/images, clipping, alpha, PNG/JPEG screenshots | stacking contexts, transforms, filters, SVG, full paint invalidation and compositing | Partial |
| Font / text | shaping interfaces, text runs/line construction, glyph raster backend interfaces | bundled/default font backend, bidi, script shaping integration, font loading/fallback | Partial |
| Browser APIs | initial Window/Document/Element bridge and storage/runtime primitives in JS engine | coherent Web IDL bindings, events, Fetch/XHR, Canvas, URL, History, timers, observers | Early |
| Security / privacy | bounded fetches, contexts/cancellation, configurable HTTP client | origin model, CORS, CSP, mixed content, permissions, sandbox policy, site isolation | Early |
| Automation | Go APIs for navigation, selector waits, click/fill, DOM inspection, Eval, layout and screenshots | robust locator/action model, keyboard/pointer fidelity, frame targeting, network-idle and tracing | Early |
| DevTools / observability | callbacks and internal diagnostic seams | structured logs, tracing, protocol, snapshots and inspector tooling | Early |
| Quality / compatibility | extensive Go regression tests, pure-Go build intent | WPT-style conformance suites, cross-platform exact-head local validation, fuzz/perf corpus | In progress |

The current engine is substantially beyond a parser-only prototype: it has a working HTTP(S)-to-DOM/script/style/layout/paint/raster path for a bounded feature set. Basic cookie and storage state is scoped to BrowserContext/Page, but this is not complete browser isolation. It is not yet a general-purpose browser: module-script graph execution, font loading, full network policy/cache, a complete browser event loop/APIs, broad CSS layout, standards security, and user-facing automation remain major gaps.

## Target layered architecture

```text
Public Go API / Automation
  Browser
    BrowserContext (cookies, storage, permissions, policies, page collection)
      Page / BrowsingContext
        Frame tree / Navigation controller / Session history
          Resource scheduler + Network service
            HTTP(S), cache, cookies, origin/security policy
          HTML parser + DOM + events + Web IDL host bindings
          JavaScript realm + task/microtask/event-loop scheduler
          CSSOM + selector/cascade + computed values
          Layout tree + formatting contexts
          Paint/compositing + display list
          Font/text/image/media services
          Raster + screenshot/PDF encoders
Cross-cutting: lifecycle, cancellation, budgets, logging, tracing, errors, deterministic tests
```

Keep module boundaries explicit and dependency direction one-way: orchestration owns lifecycle; lower-level parsers and algorithms do not depend on Page or Browser. Use interfaces at real seams (fetching, script execution, font shaping/rasterization, clock/task scheduling), not for every helper. Keep pure-Go and avoid embedding external browsers.

## Product-level milestones

### P0 — Browser framework and lifecycle (highest priority)
- Browser configuration, lifecycle, service ownership and deterministic Close.
- BrowserContext creation/close, isolated cookie/storage/permission state.
- Page creation within a context; page registry and lifecycle states.
- Frame model (main frame first), navigation controller, session history.
- Unified event/error/cancellation model and end-to-end pipeline contracts.
- Acceptance: create browser → create two isolated contexts → create pages → navigate → inspect → screenshot → close; no state leaks, races, or leaked work.

### P1 — End-to-end navigation and network foundation
- Central request/response/resource model and scheduler.
- Main document, stylesheets/imports, scripts, images, fonts and media as typed resources.
- Cookie jar, cache policy, redirect/referrer handling, request interception and priorities.
- Navigation commit/rollback, redirects, reload, stop, back/forward, lifecycle events.
- Acceptance: deterministic local-server integration suite covering concurrent resources, failures, cancellation, redirects and history.

### P2 — DOM, HTML and browser host environment
- Stable Node/Document/Element contracts, mutation semantics and selector engine.
- DOM events and propagation, forms and controls, URL/location/history.
- Web IDL-style host bindings with consistent conversions/exceptions.
- Acceptance: scripts manipulate DOM and dispatch events through supported APIs with observable lifecycle semantics.

### P3 — JavaScript runtime and event loop
- Realm ownership per page/frame and execution lifecycle.
- Task sources, microtask checkpoints, timers, Promise rejection reporting.
- Parser-blocking/defer/async script scheduling and module graph.
- Fetch/XHR, workers and messaging in later increments.
- Acceptance: deterministic scheduling tests and relevant ECMAScript/Web Platform conformance subsets.

### P4 — CSS engine and responsive style system
- CSS Syntax tokenizer/parser and robust error recovery.
- Selectors, cascade origins/layers/specificity, inheritance, custom properties.
- Computed/used values, media/container queries, viewport/device metrics.
- CSSOM and dynamic style invalidation.
- Acceptance: focused WPT-derived parser, selector, cascade and media fixtures.

### P5 — Layout engine
- Inline formatting and line boxes integrated into normal flow.
- Positioning, overflow, visibility, floats and formatting contexts.
- Flexbox, Grid, tables, intrinsic sizing and replaced elements.
- Fragmentation only after the core continuous layout model is stable.
- Acceptance: geometry corpus against reference browser outputs with documented tolerances.

### P6 — Rendering and graphics
- Stable paint invalidation, stacking contexts, transforms and clipping.
- Compositing, opacity, blend modes and filters.
- SVG and richer image formats; font discovery/loading/fallback.
- Screenshot and PDF output with deterministic resource ownership.
- Acceptance: visual regression corpus, pixel-diff tolerances and bounded memory use.

### P7 — Browser APIs and storage
- Storage partitioning, cookies, local/session storage, IndexedDB later.
- Fetch, URL, History, Canvas 2D, Resize/Intersection observers.
- Forms, selection, clipboard/permissions only where headless semantics make sense.
- Acceptance: API feature matrix and integration tests across navigation and script execution.

### P8 — Security and isolation
- Origin/site model, same-origin checks, CORS, CSP, mixed-content policy.
- Request destination restrictions, DNS/IP rebinding defenses and redirect revalidation.
- Context permissions, sandbox flags, storage partitioning and process/site isolation model where applicable.
- Acceptance: adversarial local test servers and explicit security invariants. Do not market as a hardened sandbox before this gate.

### P9 — Automation and developer experience
- Locator API, click/type/keyboard/form actions, waits and network-idle semantics.
- Console/runtime errors, request lifecycle events, tracing and diagnostics.
- Stable screenshots, DOM snapshots and optional protocol adapter.
- Acceptance: scripted end-to-end workflows without reaching into private Page internals.

### P10 — Compatibility, performance and release hardening
- WPT-derived suite and documented support matrix.
- Fuzzing for parsers, differential layout/render tests, race tests and resource stress tests.
- Benchmarks, memory ceilings, cancellation/leak tests, cross-platform CGO-disabled builds.
- Semantic versioning, API stability and security disclosure process.
- Acceptance: release criteria met for a clearly scoped browser profile.

## Delivery order and working rules

1. Prioritize P0 framework contracts and P1 end-to-end flow; do not spend long stretches adding isolated raster edge cases while framework milestones remain absent.
2. Build vertical slices: each increment should connect at least two adjacent subsystems or establish a contract required by the next layer.
3. For each subsystem, first deliver a small coherent feature set and integration test; then expand standards coverage.
4. Reuse module test files (for example, browser/page tests together, CSS tests together, layout tests together, raster tests in `raster_test.go`). Add a new test file only when a distinct package/module genuinely requires it.
5. Keep the existing fine-grained regression history, but allocate new stages to architecture milestones. Update stage status and implementation/verification progress separately.
6. Work directly on `main`. Ignore all CI results; record only user-reported local test results as verification.
7. Never label a feature complete merely because its types or interfaces exist: require an end-to-end acceptance test.

## Immediate next increments

- [x] Stage 2585: establish and record this product-level architecture roadmap and inventory.
- [x] Stage 2586–2587: implement BrowserContext ownership, lifecycle, and initial isolation coverage while preserving Browser.NewPage compatibility.
- [x] Stage 2625: add a stable main-frame handle and frame-level navigation delegation while preserving Page.Navigate compatibility.
- [x] Stage 2626: extract per-Page navigation sequencing/cancellation into the navigation-controller boundary.
- [x] Stage 2627: establish Frame parent/child ownership and snapshot traversal.
- [x] Stage 2628: associate parsed iframe elements with child Frame nodes on document commit.
- [x] Stage 2629–2632 verification gate: superseded by subsequent user-reported successful full-suite runs; no CI result is used as evidence.
- [x] Stage 2733: define child browsing-context ownership, commit/retirement, isolation, and test invariants before implementation.
- [x] Stage 2734: give each child Frame an isolated initial about:blank Document/URL; expose detached state; retire detached frames and recursively detach on Page.Close. Coverage is in page_test.go; subsequent full-suite success was reported by the user.
- [x] Stage 2735: add independent child Frame HTTP(S) document navigation using the bounded document fetcher/parser, per-frame navigation sequence/cancellation, attached-frame commit guards, and detach/Page-close cancellation.
- [x] Follow-on child-frame increments: bounded stylesheet/import/image loading, independent parser-script Runtime realms, parser-blocking classic script execution, and frame-local DOMContentLoaded/load lifecycle dispatch are present in page.go.
- [x] Child-frame external classic defer scripts: execute after parser-blocking scripts in document order, with bounded source/resource accounting and request observation; regression coverage is in page_test.go.
- [x] Child-frame external classic async scheduling implementation: bounded concurrent fetches, completion-order serial Runtime execution, async completion pumping during defer fetches, aggregate source accounting, worker join/late-response cleanup, and DOMContentLoaded-before-async-settlement ordering.
- [x] Child-frame lifecycle/transport regression fix: commit the candidate Document after parser-blocking/defer scripts but before DOMContentLoaded, preserving async continuation; abort child navigation on parser-blocking transport failures while retaining element-level HTTP-status handling.
- [x] Observer and supersession regression fix: settle outstanding async fetch responses and publish request observer callbacks before candidate commit when observers are registered (without executing async scripts early), preserve the previous Document on synchronous observer cancellation, and treat supersession after commit as retirement of the old navigation. Regression tests already exist in page_test.go; post-change full-suite validation is pending.
- [x] P0/P3 child-frame lifecycle vertical slice: child-navigation supersession during stylesheet fetch, cancellation of an outstanding async script fetch on Runtime replacement, completed-fetch-to-execution discard, nested/sibling Page.Close completion draining, and post-order Runtime retirement are covered by Stages 3640–3647. The user has reported `go test ./... -json -timeout=300s` passing on the current `main`, including the latest close-attribution and lifecycle changes. Cross-frame DOM access remains blocked on origin/security isolation.
- [x] Stage 3648: race Page.Close against concurrent completion publication across nested and sibling child Runtime owners; the user reports the full local test suite passes on the updated main head.

- [x] Stages 3650–3654: discover HTML audio/video and owned text-track resources, enforce HTML namespace and ownership boundaries, resolve poster images, select one eligible media source, and fetch selected media/text-track responses during navigation under shared cancellation and byte budgets. Coverage remains in `page_pipeline_test.go`; the user reports the full local suite passes. This is resource loading only, not media decoding/playback or WebVTT cue parsing.
