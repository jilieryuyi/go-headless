# Architecture

## Product boundary

go-headless is an independent, headless web engine written in Go. The current goal is an incremental headless web engine: HTML/CSS parsing, an initial JavaScript execution subset, style calculation and layout, with pixel rendering still under development.

The current implementation is experimental: HTTP(S) navigation, HTML5 parsing, DOM inspection/mutation, an initial embedded/inline CSS cascade subset, and an early block-flow geometry pass. It executes classic inline and external scripts through a pure-Go ECMAScript runtime, but does not yet implement the full browser JavaScript environment or paint pixels.

## Rendering configuration

- Default viewport: 2560x1440 CSS pixels (2K/QHD, 16:9), independent of host display hardware.
- Default encoded output: JPEG, quality 90.
- Supported configured output formats: JPEG and PNG.
- Browser options configure viewport dimensions, output format, and JPEG quality. Each new Page receives a value copy of the browser defaults.
- The initial block-flow layout API supports px/percentage width, signed px margins, normal-flow auto-width and horizontal auto-margin resolution, min/max width constraints, basic box-model edges, and border-box conversion. Percentage heights resolve only when the containing block has a definite height; pixel/percentage min/max-height constraints and border-box conversion are supported. Adjoining vertical margins collapse for adjacent in-flow block siblings; parent/child edge collapsing, empty-block collapsing, and BFC boundaries remain unsupported. Pixel painting and image encoding are not implemented yet.

## Page loading pipeline target

The existing navigation path is the first implementation of this pipeline, not the final architecture. The next foundation increment will separate the navigation candidate from the committed Page and make each stage independently testable:

```text
Page.Navigate
  -> Navigation candidate (generation, context, final URL, pending state)
  -> Main document fetch (shared bounded resource loader)
  -> HTML parse -> candidate DOM
  -> Resource discovery (stable document order)
  -> Resource scheduler / loader
       -> stylesheet fetch -> CSS parser -> stylesheet model
       -> classic script fetch -> script queue -> JavaScript executor
       -> image/font/media fetch -> typed resource result
  -> DOM + stylesheets + script lifecycle coordination
  -> style computation -> layout
  -> atomic candidate commit
  -> lifecycle callbacks
  -> [future] display list -> paint -> image encoding
```

The initial `HTTPResourceLoader` now backs the main-document fetch and owns request headers, redirects, response snapshots, cancellation, per-resource byte limits, and a navigation-level byte budget. Document-order discovery records stylesheet, classic/module script, and image requests without performing I/O. External classic-script bodies are now routed through the same loader and navigation budget; external stylesheets and image/font/media processing remain pending. CSS parsing must not fetch URLs. Script scheduling must not depend on a concrete JavaScript runtime implementation. The page candidate owns uncommitted document state, discovered resource records, and the aggregate budget; failed or superseded navigations cannot partially replace the active page.

The JavaScript executor boundary is deliberately independent from the loader. Each supported classic script is now dispatched through the `ScriptExecutor` interface; the default adapter preserves the current Goja-backed behavior and receives an opaque realm handle plus source URL and scheduling metadata. Later increments can move realm ownership and `Page.Eval` behind the same interface, then add parser-blocking execution, `defer`, `async`, modules, and event-loop integration without coupling those policies to HTTP code. Unsupported modes remain explicit until implemented.

The detailed incremental scope and acceptance criteria are tracked in [Stage 967 — Page loading pipeline foundation](development/967-stage-page-loading-pipeline-foundation.md). The initial contracts and discovery tests are committed, but have not yet been CI-verified. Current limitations remain: external stylesheets and images are discovered but not loaded; external classic scripts still use the legacy loading/execution path; the `ScriptExecutor` and `StylesheetProcessor` interfaces are reserved extension points rather than active adapters; browser-accurate script timing is not implemented.

## Runtime and event pipeline

```text
Browser
  └─ Page.Navigate(ctx, URL)
       ├─ build *http.Request
       ├─ shared HTTPResourceLoader / redirect handling
       ├─ bounded response buffering
       ├─ OnRequest(request, response snapshot)
       ├─ HTML5 parse -> candidate Document
       ├─ document-order resource discovery (subresource fetching is incremental)
       ├─ create a candidate Goja runtime and document-bound DOM bridge
       ├─ install limited document / Element DOM bridge
       ├─ execute supported classic inline/external scripts in document order
       │    └─ external script GET -> bounded buffer -> OnRequest(request, response snapshot)
       ├─ commit Document + runtime/bridge + URL/status/headers (only after scripts succeed)
       ├─ dispatch queued JS-originated DOM changes -> OnChange(Document)
       └─ OnLoad(Page)

Page.Eval(ctx, source)
  └─ serialized execution in the active page-owned runtime
       ├─ shared globals and DOM bridge from navigation scripts
       ├─ context interruption and execution/source bounds
       └─ queue Eval-originated DOM changes -> OnChange after Eval unlocks

Page / Document
  └─ public Element mutation methods
       └─ Document change notification -> Page.OnChange(Document)
```

The request hook receives an independent response snapshot with a readable body for both navigation and external classic-script requests. When the configured HTTP client follows redirects, the callback's request argument is taken from `Response.Request` so it matches the returned response; intermediate redirect hops are not separately reported. The navigation/script loader retains its own buffered copy so hook consumption or closure cannot deprive the parser/runtime of bytes. The initial JS bridge supports document lookup/query, element creation, same-document child insertion/removal, and element attribute, text and HTML-fragment operations; script-originated mutations use the same public Element methods and are delivered after the candidate document is committed. Module scripts, parser-time execution, async/defer scheduling, timers, workers, fetch/XHR and a full event loop are not implemented. DOM change events cover mutations performed through public package APIs; they do not observe arbitrary out-of-band changes to parser internals.

## Static rendering pipeline

The current executable pipeline ends after the initial layout geometry stage. Display-list construction, rasterization, and image encoding remain planned.

```text
Navigation -> HTML5 parser -> DOM tree
                         CSS sources -> CSS parser
                                           |
                                     Cascade / styles
                                           |
                                      Layout
                                           |
                                  Display list / Paint
                                           |
                                  JPEG (default) / PNG
```

## Layer boundaries

| Area | Responsibility |
| --- | --- |
| Public API | Browser, Page, Document, render options and computed-style inspection |
| HTML / DOM | Parsing, nodes, traversal, mutation |
| CSS | Tokenization, stylesheet parsing, selectors, cascade, computed values |
| Layout | Viewport, box model, block/inline formatting, flex/grid |
| Paint | Display list, text/images, clipping, rasterization and encoding |
| Network | Navigation and resource-loading policy |

## Invariants

1. Core code builds with `CGO_ENABLED=0`.
2. Never launch or embed Chrome, Chromium, Firefox, or WebKit.
3. Rendering uses a deterministic CSS-pixel viewport, not implicit host monitor detection.
4. Mutable document/style state belongs to a page.
5. Network and long-running operations honor context cancellation.
6. Bound document, resource, image, and layout allocations.
7. Document unsupported standards features explicitly.
8. Use WHATWG/W3C specifications and web-platform-tests as references.

## Security

This is experimental software, not a hardened sandbox. Applications processing untrusted URLs must supply a restricted HTTP transport, enforce destination allowlists, and apply network isolation. Future stylesheet/image/font loading must defend against private-network access, redirects, DNS rebinding, and resource exhaustion.


## Persistent page JavaScript evaluation

Each successful navigation builds a candidate Goja runtime and DOM bridge, executes supported classic scripts, and then publishes the Document and its matching runtime/bridge as one committed page state. Pages without executable scripts still receive an initialized realm. A script failure leaves the previously committed Document/runtime/bridge intact.

`Page.Eval(ctx, source) (any, error)` runs source in the active realm, so globals created by navigation scripts and earlier Eval calls remain visible. Results use Goja's Go `Export` conversion; both JavaScript `null` and `undefined` convert to nil. Calls are serialized per Page because Goja runtimes are not concurrency-safe. Eval-triggered document mutations are collected during execution and dispatched through OnChange after the runtime lock is released, avoiding callback re-entry deadlocks.

Eval honors the caller context and the same bounded execution duration and source-size ceiling used for classic scripts. It is intended for trusted application code only and is not a security sandbox. The current runtime still lacks modules, timers, event-loop scheduling, async task execution, fetch/XHR and full browser APIs.
