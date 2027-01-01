# Architecture

## Product boundary

go-headless is an experimental, pure-Go headless browser engine. It owns a bounded end-to-end path from browser/context creation through HTTP(S) navigation, HTML parsing, DOM and JavaScript work, CSS style computation, layout, display-list construction, rasterization, and screenshot encoding. It does not embed Chrome, Chromium, WebKit, Firefox, Node.js, or CGO.

The implementation is materially beyond a parser prototype, but it is not a general-purpose or security-hardened browser. The product-level target, subsystem inventory, P0–P10 milestones, and acceptance gates are maintained in [Browser Architecture Roadmap](browser-architecture-roadmap.md). This file records the current architecture and explicit boundaries.

## Current subsystem inventory

| Subsystem | Implemented foundation | Important remaining gaps |
| --- | --- | --- |
| Browser lifecycle | Browser options/defaults, shared transport, BrowserContext page ownership, deterministic close | Permissions, complete context policy/service registry, broader lifecycle events |
| Context state | Per-context HTTP cookie jar, origin-keyed local storage, per-page session storage | Full Web Storage Web API integration/edge semantics, IndexedDB, partitioning policy |
| Page/navigation | Page creation, navigation sequencing/cancellation, candidate document commit, callbacks and response metadata, `Page.Stop`, `Page.Reload`, bounded per-Page history with same-document fragment commits/traversal | Full navigation/lifecycle event model |
| Frames | Stable main-frame handle; parent/child Frame tree; child Documents and independent HTTP(S) navigation; bounded stylesheets/imports/images; isolated parser-script realms with classic parser-blocking, defer and async scheduling | Dynamic iframe mutation synchronization and broader frame lifecycle/event semantics |
| Network/resources | Bounded HTTP resource loader, redirects, cancellation, byte budgets, main/child documents, stylesheets/CSS imports/classic scripts/images and CSS background images; explicit audio/video URLs and owned text tracks are now discovered as typed media requests | Cache, complete request policy/priorities, font loading, media source selection/decoding, module graph, fetch interception |
| HTML/DOM | HTML5 parser, resumable parser session, Document/Element lookup, serialization and mutation APIs; JavaScript EventTarget capture/target/bubble dispatch with cancellation and listener options | Engine-owned Node API, broader DOM APIs, forms, ranges, shadow DOM and observers |
| JavaScript | In-tree pure-Go ECMAScript runtime, persistent page realm, Eval, initial DOM bridge, isolated child-frame parser realms, classic parser-blocking/defer/async coordination | Full Web IDL host environment, task/event loop, timers, modules, workers, Fetch/XHR |
| CSS | Tokenization/parsing subset, selector matching, cascade, inheritance, media subset and computed styles | Full CSS Syntax/Selectors/CSSOM, cascade layers/custom properties, broad value resolution |
| Layout | Block flow, box model, margin collapse/BFC work, measured inline-flow geometry | Complete inline formatting, positioning/floats, flex/grid/tables/fragmentation |
| Text/paint/raster | Display list, caller-supplied text shaping/rasterization path, backgrounds/borders/text/images, clipping and alpha, PNG/JPEG | Built-in font discovery/fallback, bidi, SVG, stacking contexts, transforms/filters, complete invalidation/compositing |
| Automation | Navigate, selector wait, click/fill, Eval, DOM inspection, layout and screenshot APIs | Robust locator/action model, keyboard/input fidelity, network-idle, frame targeting and tracing |
| Security | Bounded resource loading, cancellation, context boundaries | Origin/CORS/CSP/mixed-content enforcement, destination policy, sandbox/site isolation |

A type or interface alone does not satisfy a milestone: a feature is considered implemented only when its end-to-end behavior is exercised by integration tests.

## Ownership and lifecycle

```text
Browser
  ├─ shared configuration and HTTP transport defaults
  ├─ default BrowserContext
  └─ BrowserContext (independent close boundary)
       ├─ context HTTP client + cookie jar
       ├─ origin-keyed local storage areas
       └─ Page collection
            ├─ per-page session storage
            ├─ navigation controller (sequence + cancellation)
            ├─ committed Document + JS runtime owner
            ├─ resource snapshots/errors
            └─ Frame tree (main frame + parsed iframe elements)
```

A BrowserContext shares its cookie jar and local-storage areas among its pages; separate contexts receive independent instances. Session storage belongs to an individual Page. Closing a context closes its owned pages; closing the Browser closes all pages and contexts and releases idle connections owned by its transport.

The main Frame is a stable handle. The frame tree associates iframe elements found in a committed document with child Frame nodes and exposes parent/child snapshots. Child frames have independent Documents, HTTP(S) navigation transactions, resource snapshots and isolated parser-script Runtime sessions. Their current resource path includes stylesheets and recursive CSS imports, images and CSS background images. Classic parser-blocking scripts execute in document order; external defer scripts execute in document order; bounded external async fetches are processed in fetch-completion order. Child DOMContentLoaded follows defer execution without waiting for outstanding async scripts, while load waits for async settlement and commit. Frame detach, Runtime replacement and Page.Close are covered by deterministic lifecycle and cancellation regressions. Dynamic iframe mutation synchronization remains future work.

## Navigation and resource pipeline

```text
Page.Navigate(ctx, URL)
  -> navigation generation / cancellation controller
  -> bounded main-document fetch
  -> resumable HTML5 parse and resource discovery
  -> stylesheet + recursive @import loading
  -> classic-script checkpoints and ScriptExecutor
  -> discovered image resource loading
  -> style computation and layout
  -> candidate document/runtime/resource state commit
  -> queued DOM-change and load callbacks
  -> display list -> raster -> PNG/JPEG screenshot
```

Navigation work is built as a candidate and only publishes the new document/runtime/resource state when required stages succeed. Failed or superseded navigation must not partially replace the committed page. The navigation controller linearizes new navigation intents, owns the active cancellation function, and prevents a stale candidate from committing. The shared resource loader centralizes HTTP requests, redirects, response snapshots, cancellation, per-response limits, and navigation-wide byte budgets. Current integrated resource paths include the main document, external stylesheets and CSS imports, classic scripts, and discovered `img[src]` resources. The resource-kind model is broader than the set of resource types currently fetched end to end; fonts, media, and module-script graphs must not be treated as implemented merely because their kinds are declared.

### Navigation-control contract (P1-04)

Navigation controls must operate on the existing candidate transaction rather than mutating the committed page eagerly. `Page.Stop() bool` requests cancellation of the active main-frame navigation by snapshotting its cancel function under the navigation mutex and invoking it after unlocking. It does not close the Page or clear the committed snapshot; it returns false when no cancellation function is active. `Page.Reload(ctx)` snapshots the committed final URL and sends it through the ordinary navigation candidate pipeline, so successful reloads replace the committed state atomically and failed reloads preserve the previous Document/runtime/resources.

#### Session-history semantics and implementation status

- A Page owns an independent, ordered session-history list and a current-entry cursor. A newly created Page has no entries; its first successful main-frame navigation creates the first entry.
- Only a successfully committed top-level cross-document navigation changes history. A redirect chain creates one entry containing the final committed URL, never intermediate redirect URLs. A failed, cancelled, superseded, or pre-commit navigation creates no entry and leaves the cursor unchanged.
- A successful explicit `Navigate` from an existing entry truncates all forward entries and appends one new entry, including when the target URL equals the current URL. Child-frame navigations do not affect the Page's top-level history.
- `Reload` replaces/revalidates the current entry by reloading its committed URL; it does not append an entry or truncate forward history. A failed reload leaves both the current entry and committed page unchanged. `Stop` never changes history.
- A same-document fragment navigation appends an entry while retaining the same Document and Runtime. Fragment-only changes are not sent through the network pipeline. Back/Forward traversal between fragment entries updates the active URL/history cursor without replacing the Document or Runtime. The initial history slice does not claim support for JavaScript `pushState`/`replaceState`; those require a separate URL/security and event contract.
- Back/Forward traversal targets an existing entry. Cross-document traversal loads the target URL through the ordinary candidate pipeline and moves the cursor only after commit; failure/cancellation leaves the old entry and cursor active. Same-document traversal changes the active URL/entry without replacing the Document or Runtime. Traversal does not create a new entry or truncate the forward list.
- The first implementation stores URL and navigation kind only; it does not promise BFCache, form/scroll restoration, persisted JS heaps, or arbitrary per-entry state. Retain at most 50 entries per Page. When appending at capacity, first discard the forward suffix (if any), then evict the oldest entry and decrement the cursor before appending; the newly appended entry becomes current. This deterministic cap bounds memory independently for each Page.

Implemented: successful top-level cross-document commits append the final committed URL; redirects therefore contribute one final entry. A successful Reload replaces the current entry rather than appending. Failed or cancelled navigation does not mutate history. New navigation truncates the forward suffix, and the list is capped at 50 entries per Page with oldest-entry eviction. `Page.Back(ctx)` and `Page.Forward(ctx)` load the target entry through the normal candidate pipeline and move the cursor only at the commit boundary; they validate the expected cursor/target under the commit locks so a changed history cannot be traversed from a stale snapshot. Redirects during traversal update the traversed entry to the newly committed final URL. Same-document fragment behavior remains unimplemented; do not approximate it by replacing the Document/Runtime.

The parser exposes a resumable session and the pipeline has script/resource checkpoint contracts. The supported JavaScript model remains limited to classic scripts. Main and child frame pipelines coordinate parser-blocking scripts, external defer scripts and bounded external async fetches with frame-local lifecycle ordering. A navigation-owned scheduler supplies FIFO task turns, quiescent microtask checkpoints, Promise-job draining and deferred Promise rejection lifecycle notifications; it is not yet a general browser event loop. A deterministic injectable-clock timer deadline scheduler supplies stable deadline ordering, one-shot cancellation and interval rescheduling. JavaScript `setTimeout`, `clearTimeout`, `setInterval` and `clearInterval` are connected to it; expired callbacks are promoted to FIFO tasks and invoked on the Runtime owner at a subsequent task turn. The page Runtime owner also waits for the next scheduler deadline and dispatches due timer tasks on its own goroutine, so a timer can fire while no navigation request is active. The owner recomputes the next deadline after each request or callback, allowing callback-created timers and interval rescheduling to participate in subsequent waits. Module scripts and workers are not implemented, and ordinary `queueMicrotask` callback exceptions are retained as internal diagnostics rather than surfaced through a complete global error-event contract. Resource failures and unsupported modes must remain explicit rather than being silently described as browser-compatible.

## DOM and JavaScript ownership

Each committed Page owns its current Document and matching JavaScript runtime/DOM bridge. Successful navigation publishes the candidate document and runtime together; a script failure leaves the previous committed state intact. `Page.Eval` uses the persistent page realm, so globals survive between navigation scripts and Eval calls. Runtime execution is serialized per page, honors caller cancellation and execution/source bounds, and dispatches queued DOM-change notifications after releasing the runtime lock.

The DOM bridge is an initial subset. It supports common document lookup/query, element creation, and selected child/attribute/text/HTML-fragment operations. This is not a complete Window/Document/Element Web IDL implementation. Public Go DOM mutation APIs provide change notifications; arbitrary mutation of internal parser nodes is not an observable public mutation contract.

## CSS and layout

CSS parsing, selectors, cascade, media evaluation, and computed values are bounded subsets. Top-level selector-list parsing currently uses strict/unforgiving semantics where the implementation's parser and tests require it; forgiving parsing is separately scoped to supported functional pseudo-classes. Full CSS Syntax recovery, full Selectors conformance, CSSOM, cascade layers, complete custom-property substitution, and broad shorthand/value resolution remain future work.

Layout currently provides a deterministic CSS-pixel viewport, box-model and block-flow geometry, supported margin collapsing/BFC boundaries, and measured inline text geometry through caller-supplied shaping contracts. It is not a complete CSS formatting engine: positioning, floats/clearance, Flexbox, Grid, tables, intrinsic sizing, and fragmentation remain incomplete. Geometry support must be assessed feature by feature rather than inferred from the existence of a LayoutBox.

## Display list, text, and raster output

The display-list builder translates supported layout into ordered CSS-pixel paint commands. The pure-Go raster backend handles the supported background, border, text-mask, and image commands, viewport/overflow clipping, alpha compositing, and PNG/JPEG encoding. Browser options configure viewport dimensions, output format, and JPEG quality; defaults are 2560×1440 and JPEG quality 90. `Page.Screenshot()` uses the configured output format. Text-bearing screenshots use `Page.ScreenshotWithText(shaper, rasterizer)` with compatible caller-supplied font backends.

This is a bounded paint model, not full CSS painting. Complete inline formatting, font discovery/loading/fallback, bidi, SVG, stacking contexts, transforms, filters, blending, and full paint invalidation/compositing remain incomplete.

## Public automation surface

The current Go API includes Browser/BrowserContext/Page creation and shutdown, navigation, URL/status/response metadata, DOM inspection and mutation, `WaitForSelector`, `Click`, `Fill`, `Eval`, layout inspection, display-list access, and screenshot output. These are initial primitives, not a complete WebDriver/Playwright-style automation system. Reliable locators, keyboard and pointer fidelity, frame targeting, network-idle semantics, tracing, and protocol support remain roadmap items.

## Cross-cutting invariants and security

1. Core code must remain buildable with `CGO_ENABLED=0`.
2. Never launch or embed an external browser engine.
3. Use deterministic CSS-pixel viewport settings; never infer the host monitor.
4. Mutable document/runtime state is owned by the relevant Page; context state is scoped to BrowserContext.
5. Network and long-running work must honor cancellation.
6. Bound document, resource, script, layout, and raster allocations.
7. Keep navigation candidate state separate from committed state.
8. Document unsupported behavior and test the actual end-to-end contract.
9. Use WHATWG/W3C specifications and web-platform-tests as compatibility references.

This project is not a hardened sandbox. Applications processing untrusted URLs must supply restricted transports and network policy. Origin checks, CORS, CSP, mixed-content restrictions, destination allowlists, redirect/DNS-rebinding defenses, permissions, and site/process isolation are future security milestones.

## Delivery priority

The framework-first order is authoritative in [Browser Architecture Roadmap](browser-architecture-roadmap.md): finish P0 lifecycle/context/frame contracts, then P1 navigation/resource integration, before spending extended effort on isolated standards edge cases. Each vertical slice must include focused module tests and an end-to-end acceptance path. Keep related tests in existing module test files; add a new test file only for a genuinely separate package or subsystem.
