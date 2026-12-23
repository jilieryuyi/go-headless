# Architecture

## Product boundary

go-headless is an independent, headless web engine written in Go. The current goal is an incremental headless web engine: HTML/CSS parsing, an initial JavaScript execution subset, style calculation and layout, and a bounded pure-Go pixel-rendering/screenshot path that remains under active development.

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

The page-owned `HTTPResourceLoader` now backs the main document, external stylesheets, recursive CSS `@import` resources, external classic scripts, and discovered `img[src]` resources. It centralizes request headers, redirects, response snapshots, cancellation, per-resource limits, and a navigation-wide byte budget. External CSS rules are merged at their owning `link` nodes in DOM order; disabled/alternate and basic media-type filtering are applied. Image response bytes are retained with the committed page, while image decoding and paint remain future work. The page candidate owns the uncommitted document, discovered resources, fetched response snapshots, script execution records, stylesheet models, resource errors, and aggregate budget; failed or superseded candidates cannot partially replace the active page.

The JavaScript executor boundary is deliberately independent from the loader. Each supported classic script is now dispatched through the `ScriptExecutor` interface; the default adapter preserves the current in-tree pure-Go `js` runtime and receives an opaque realm handle plus source URL and scheduling metadata. Later increments can move realm ownership and `Page.Eval` behind the same interface, then add parser-blocking execution, `defer`, `async`, modules, and event-loop integration without coupling those policies to HTTP code. Unsupported modes remain explicit until implemented.

The detailed incremental scope and acceptance criteria are tracked in [Stage 967 — Page loading pipeline foundation](development/967-stage-page-loading-pipeline-foundation.md) and [Stage 968 — External stylesheet loading](development/968-stage-external-stylesheet-loading.md). The contracts, loader integrations, and regressions are committed, but exact-head CI remains pending. Current limitations include responsive `srcset`, CSS `url()` resources, font/media loading and decoding, image decoding, viewport-aware media feature queries, full CSSOM, alternate stylesheet selection, `Page.Eval`'s direct page-owned JavaScript realm ownership, parser-time/async/defer scheduling, module graph execution, and full DOMContentLoaded/load lifecycle semantics.

## Runtime and event pipeline

```text
Browser
  └─ Page.Navigate(ctx, URL)
       ├─ build *http.Request
       ├─ shared HTTPResourceLoader / redirect handling
       ├─ bounded response buffering
       ├─ OnRequest(request, response snapshot)
       ├─ HTML5 parse -> candidate Document
       ├─ document-order resource discovery
       ├─ fetch external stylesheets + recursive @import through shared resource loader
       ├─ fetch/retain img[src] resources (individual image failures are non-fatal)
       ├─ create a candidate in-tree JavaScript runtime and document-bound DOM bridge
       ├─ install limited document / Element DOM bridge
       ├─ execute supported classic inline/external scripts through ScriptExecutor
       │    └─ shared resource loader -> bounded buffer -> OnRequest(request, response snapshot)
       ├─ commit Document + runtime/bridge + resource snapshots + URL/status/headers (only after required stages succeed)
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

The executable rendering pipeline now extends beyond the display-list stage. `Document.DisplayList(width, height)` and `Page.DisplayList()` convert supported layout into deterministic CSS-pixel paint commands; shaping-backed variants add measured text fragments and supported replaced-image commands while preserving paint order. The pure-Go raster backend paints supported backgrounds, borders, text masks, and images, applies viewport/overflow clipping and alpha compositing, and encodes PNG or JPEG. `Page.Screenshot()` uses the configured output format; text-bearing pages use `Page.ScreenshotWithText(shaper, rasterizer)` with matching caller-supplied font backends. This remains a bounded renderer: complete inline formatting, SVG, stacking contexts, transforms, filters, and full CSS paint semantics are not implemented.

The CSS cascade and paint model still implement only a bounded subset of border semantics. The raster backend supports several border styles and corner geometry where represented by paint commands, but this does not imply complete CSS border shorthand/style/color conformance.

```text
Navigation -> HTML5 parser -> DOM tree
                         CSS sources -> CSS parser
                                           |
                                     Cascade / styles
                                           |
                                      Block layout
                                           |
                                Display-list builder
                         (backgrounds, borders, text, images)
                                           |
                                  Pure-Go rasterizer
                                           |
                                      PNG / JPEG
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

Each successful navigation builds a candidate in-tree JavaScript runtime and DOM bridge, executes supported classic scripts, and then publishes the Document and its matching runtime/bridge as one committed page state. Pages without executable scripts still receive an initialized realm. A script failure leaves the previously committed Document/runtime/bridge intact.

`Page.Eval(ctx, source) (any, error)` runs source in the active realm, so globals created by navigation scripts and earlier Eval calls remain visible. Results use the runtime's Go-value export conversion; both JavaScript `null` and `undefined` convert to nil. Calls are serialized per Page because in-tree JavaScript runtimes are not concurrency-safe. Eval-triggered document mutations are collected during execution and dispatched through OnChange after the runtime lock is released, avoiding callback re-entry deadlocks.

Eval honors the caller context and the same bounded execution duration and source-size ceiling used for classic scripts. It is intended for trusted application code only and is not a security sandbox. The current runtime still lacks modules, timers, event-loop scheduling, async task execution, fetch/XHR and full browser APIs.


## Inline text shaping contract

The current inline text pipeline extracts DOM text and applies a bounded CSS white-space preprocessing pass. The font boundary is defined in `text_metrics.go`: a `TextShaper` implementation returns exact text clusters, measured CSS-pixel advances, legal soft-wrap opportunities, and ascent/descent/line-gap metrics. `ValidateShapedText` checks the backend contract; `ResolveTextLineHeight` resolves the currently supported `normal`, unitless, and px forms. There is not yet a concrete shaper, line builder, glyph rasterizer, or text paint command. The interface deliberately avoids guessed rune widths.


## Measured inline line construction

`BuildTextLines(items, maxWidth, shaper)` converts normalized inline items into measured line fragments. The caller supplies a `TextShaper`; the builder validates cluster coverage and metrics, uses measured advances, and wraps only at backend-declared opportunities. It preserves explicit hard breaks (including empty lines) and prevents `nowrap` items from introducing soft breaks while still allowing a prior legal break. Output includes line positions, widths, heights, baselines, and fragment positions. This greedy builder is not yet connected to block layout or display-list text painting, and no concrete font backend is included.


## Measured inline text geometry

The optional `LayoutWithTextShaper` path attaches measured `TextLine` geometry to text-only `LayoutBox` nodes using the box content width and a caller-supplied `TextShaper`. It preserves nested inline styles and hard breaks. Boxes with block children are intentionally excluded until inline-flow groups can be interleaved with block placement. Text lines are geometry only: the display list and raster backend do not paint them yet.


## Interleaved inline-flow groups

The optional shaping-backed layout path splits inline text into measured `InlineFlowGroup` values around block children represented in the layout tree. Group heights contribute to the parent content height and shift subsequent block subtrees. This is a bounded integration; margin-collapse and height-constraint recomputation around inline groups, atomic inline placement, and text painting remain incomplete.


## Text display-list commands

The optional `DisplayListWithTextShaper` API emits `PaintText` commands carrying shaped cluster text, CSS text style, measured rectangle, color, and baseline. Inline groups are interleaved with block-child painting by their flow index. The legacy `DisplayList` remains text-free. No glyph rasterizer or image encoder is included yet.


## First raster backend

The first raster backend consumes background and solid-border commands, clips to the viewport, composites alpha in display-list order, and encodes PNG with the standard library. Text commands fail explicitly until glyph rasterization is integrated.
