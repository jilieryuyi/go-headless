> [!WARNING]
> **Experimental project — under active development and testing.** This project is not production-ready. APIs, behavior, and supported features may change without notice; functionality may be incomplete or unstable. Do not rely on it for production workloads.

# go-headless

[English](README.md) | [简体中文](README.zh-CN.md)

A native Go headless browser engine for HTML/CSS parsing, an initial JavaScript runtime, style calculation, and layout — built with no dependency on Chrome, Chromium, WebKit, Node.js, or CGO.

> **Status:** Experimental development. The engine includes HTTP navigation, HTML5 parsing, DOM inspection/mutation, classic JavaScript execution, a bounded CSS/layout subset, shaping-backed text layout, an ordered display list, and a pure-Go raster/screenshot path for supported backgrounds, borders, text, and images. Full browser automation and broad standards compatibility remain incomplete.

## Rendering defaults

The default rendering viewport is **2560 × 1440 pixels (2K/QHD, 16:9)**, independent of the host machine's physical display. The default image output format is **JPEG** at quality 90. Both viewport dimensions and output format can be configured with browser options:

```go
browser, err := goheadless.New(
    goheadless.WithViewport(1920, 1080),
    goheadless.WithOutputFormat(goheadless.FormatPNG),
)
```

Supported configured output formats are JPEG (default) and PNG. The raster backend exposes PNG and JPEG encoders; JPEG quality defaults to 90 and can be configured from 1 to 100. `Page.Screenshot()` uses the configured format. Pages containing text paint commands require `Page.ScreenshotWithText(shaper, rasterizer)` with matching caller-supplied font backends; image decoding/painting is supported for bounded HTML image resources. This is a deliberately limited renderer, not full browser rendering.

## Architecture at a glance

The engine is organized as a layered, page-owned pipeline:

```text
Browser (shared HTTP client + defaults)
  └─ Page (navigation state, callbacks, response metadata)
       ├─ Network: request -> bounded body buffer -> response hook
       │    └─ HTTP(S) navigation / classic external scripts
       └─ HTML5 parser -> Document / DOM tree
            ├─ DOM inspection and mutation notifications
            ├─ JavaScript runtime -> supported classic scripts + DOM bridge
            ├─ CSS: tokenize -> parse -> selector match -> cascade
            └─ Style computation -> block-flow layout
                 └─ display list -> bounded raster -> JPEG or PNG
```

The public API is exposed through Browser, Page, Document, and Element. Browser configuration and the HTTP client are shared; each Page owns its current document, navigation metadata, and lifecycle state. DOM nodes and computed document state are page-local. The network layer uses a shared bounded resource loader for navigation, external stylesheets/imports, classic scripts, and supported HTML image resources. CSS parsing/cascade and layout remain bounded subsets. Display-list generation, pixel rasterization, PNG/JPEG encoding, and screenshot APIs are implemented for the supported paint model; full browser automation and broad browser compatibility remain future work.

Lifecycle hooks observe implemented boundaries: `OnLoad` fires after HTML parsing, supported classic-script scheduling (parser-blocking, deferred, and asynchronous external scripts), and the resulting Document commit have completed. Parser-blocking scripts execute at their parser boundary; deferred scripts retain document order; asynchronous external scripts may execute as their fetches complete. The runtime remains deliberately incomplete: module scripts and the full browser event-loop API are not implemented.


## Concurrency and DOM handle ownership

A `Document` and its `Element` values are live handles to the same mutable DOM tree, not immutable snapshots. Calls that traverse or mutate that tree (including selector queries, text/HTML reads, and element mutations) are not generally safe when made concurrently from multiple goroutines. Callers must serialize direct Go access to a given document and its elements, and must not assume that the Page's internal locks make retained DOM handles independently thread-safe.

`Page.Eval` serializes JavaScript execution within a Page, but that serialization does not extend to arbitrary direct Go calls on `Document` or `Element` handles. Avoid mixing direct DOM access with JavaScript execution or other DOM operations from concurrent goroutines unless the application provides synchronization.

This limitation is distinct from APIs that explicitly provide synchronized resource access or defensive snapshots; those guarantees apply only to the documented resource/snapshot APIs and do not make the underlying DOM tree safe for concurrent traversal or mutation.

## Design goals

- **Pure Go:** keep the core buildable with `CGO_ENABLED=0`.
- **Own the engine:** implement browser-facing modules in this repository; use focused Go libraries only where they provide well-defined primitives.
- **Standards-led:** use WHATWG and W3C specifications as the compatibility reference.
- **Incremental compatibility:** document support honestly and test each feature.
- **Headless-first:** prioritize deterministic page loading, inspection, and raster output before any GUI.

## Page lifecycle hooks

Pages expose three navigation/document events:

- `Page.OnLoad(func(*Page))` runs after a successful navigation has parsed the HTML, completed the supported classic-script lifecycle (parser-blocking, deferred, and asynchronous external scripts), and installed the new Document.
- `Page.OnChange(func(*Document))` runs after a public DOM mutation changes the document (attribute, text, HTML-fragment, or element-tree operations).
- `Page.OnRequest(func(*http.Request, *http.Response))` observes navigation and external classic-script requests and their responses. Each callback gets a readable response-body snapshot; consuming or closing it does not consume the navigation parser's or script runtime's independent buffer. After redirects, the request argument identifies the request that produced the returned response; intermediate redirect hops are not separately reported.

Example:

```go
import (
    "fmt"
    "io"
    "net/http"

    "github.com/jilieryuyi/go-headless"
)
```

```go
page.OnLoad(func(p *goheadless.Page) {
    fmt.Println("loaded:", p.URL())
})
page.OnChange(func(doc *goheadless.Document) {
    fmt.Println("document changed:", doc.Title())
})
page.OnRequest(func(req *http.Request, resp *http.Response) {
    body, _ := io.ReadAll(resp.Body)
    fmt.Println(req.Method, req.URL, resp.StatusCode, len(body))
})
```

The initial JavaScript runtime is implemented in the repository's own pure-Go `js` package. Its limited DOM bridge supports document lookup/query, element creation, child insertion/removal, attributes, text and HTML-fragment operations. Supported classic scripts follow their scheduling class: parser-blocking scripts execute during parsing, deferred scripts execute in document order after parsing, and asynchronous external scripts execute as fetches complete. Navigation waits for the supported script lifecycle before firing the corresponding document/load events. This is still a limited model: module scripts and the general browser event-loop API are unsupported. A fatal parser-blocking script error returns a navigation error and leaves the previously committed page document intact; asynchronous script errors are reported through the supported script error path.

## Evaluating JavaScript on a page

After a successful navigation, `Page.Eval(ctx, source)` evaluates code in that page's persistent JavaScript realm. It shares globals and the same `window` / `document` bridge used by supported classic scripts; separate Eval calls preserve global state. The method returns the last expression converted to a Go value (the runtime's Go-value export representation); JavaScript `null` and `undefined` both return `nil`.

```go
value, err := page.Eval(ctx, `globalThis.answer = 40 + 2; answer`)
if err != nil {
    log.Fatal(err)
}
fmt.Println(value) // 42
```

A successful subsequent navigation installs a fresh JavaScript realm for the new document. Eval before a successful navigation returns an error. Each evaluation is bounded by the script source-size and execution-time limits and can be interrupted through its context. Runtime calls are serialized per Page. Eval-triggered DOM changes are delivered through `Page.OnChange` after evaluation returns.

**Security and limitations:** Eval executes trusted caller-supplied code with access to the page's DOM bridge; it is not a sandbox for untrusted JavaScript. The runtime remains an incomplete browser subset: public browser event-loop APIs, timers, modules, workers, fetch/XHR and full browser APIs are not provided.

## Current capabilities

- Create a browser instance and isolated page objects.
- Navigate to HTTP and HTTPS URLs using Go's `net/http`.
- Parse response bodies with an HTML5 parser.
- Execute classic inline and external JavaScript with an embedded pure-Go ECMAScript runtime before firing `Page.OnLoad`.
- Expose an initial `document` / element DOM bridge for lookup, selectors, element creation, tree insertion/removal, attributes, text and HTML-fragment mutations.
- Read the document title and serialized HTML.
- Query elements by simple tag, ID, or class selectors.
- Compute an initial subset of CSS styles from embedded `<style>` blocks and inline `style` attributes, including basic specificity, source order, `!important`, and inheritance.
- Inspect response status, final URL, and headers.
- Inspect the ordered paint model with `Document.DisplayList(width, height)` / `Page.DisplayList()` or use `Page.Screenshot()` for the configured PNG/JPEG format.
- Render measured text through the optional shaping-backed layout/display-list APIs and `Page.ScreenshotWithText(shaper, rasterizer)`; callers provide matching font shaping and glyph rasterization backends.
- Decode and paint bounded PNG/JPEG/GIF image resources for supported block and atomic inline image boxes.

The JavaScript environment is an initial subset: supported classic scripts include parser-blocking, deferred, and asynchronous external scheduling; deferred scripts retain document order, while asynchronous external scripts are scheduled as their fetches complete. Module scripts, general browser event-loop APIs, timers, workers, fetch/XHR and full browser APIs are not implemented. Script source and execution time are bounded; fatal navigation-script errors do not replace the previously committed document. The DOM query and CSS selector APIs are intentionally incomplete. CSS parsing, selectors, cascade, and computed values cover only an initial subset. Layout supports only a bounded block-flow and optional shaping-backed inline subset; raster output and screenshot APIs exist for supported paint commands, but full CSS layout/painting and automation are not implemented.

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/jilieryuyi/go-headless"
)

func main() {
    ctx := context.Background()

    browser, err := goheadless.New()
    if err != nil { log.Fatal(err) }
    defer browser.Close()

    page, err := browser.NewPage()
    if err != nil { log.Fatal(err) }
    if err := page.Navigate(ctx, "https://example.com"); err != nil { log.Fatal(err) }

    title, err := page.Title()
    if err != nil { log.Fatal(err) }
    fmt.Println(title)
}
```

## Development

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

See [docs/architecture.md](docs/architecture.md) and [docs/roadmap.md](docs/roadmap.md) for the architecture and staged plan. For the product target, delivery sequence, MVP acceptance gates, and immediate priorities, see the [Browser MVP Delivery Plan](docs/browser-mvp-delivery-plan.md).

## Current layout subset

The first layout pass is available through `Page.Layout()` (using the page's configured viewport) or `Document.Layout(width, height)`. It returns block-flow geometry for block-level elements, with CSS-pixel width/height, percentage widths, signed margins, percentage heights against definite containing blocks, min/max heights, adjacent block-sibling margin collapsing, CSS normal-flow auto-width and horizontal auto-margin resolution, min/max width constraints (including percentages), margin/padding/border shorthands, and `box-sizing: border-box`. This is not a complete CSS layout engine: inline formatting and text metrics, parent/child margin collapsing, intrinsic sizing, positioning, flexbox, and grid are not implemented. Layout does not yet produce a screenshot or encoded image.


Text extraction for the next rendering stage is available through `Document.TextRuns()`. It preserves DOM text-node order and whitespace and attaches the modeled computed text-style subset; it does not perform inline layout, font measurement, or rendering.


The initial inline text preprocessing step is available through `FormatTextRuns()`: it models the common `white-space` modes, cross-run collapsible whitespace, and preserved segment breaks. It does not measure glyphs or construct lines.


The text shaping boundary is defined by `TextShaper` and `ShapedText` in `text_metrics.go`. A backend must provide shaped clusters, measured advances, legal break opportunities, and font ascent/descent/line-gap metrics. `ResolveTextLineHeight()` supports `normal`, unitless multipliers, and px values. No concrete font backend or text renderer is included yet.


Measured inline line construction is available through `BuildTextLines(items, maxWidth, shaper)`. It uses provider-supplied shaped clusters and advances, wraps only at declared opportunities, honors hard breaks and nowrap segments, and returns positioned line fragments with line metrics. A concrete font backend and integration into block layout/display-list painting are still pending.


### Measured text-line geometry

`Document.LayoutWithTextShaper` and `Page.LayoutWithTextShaper` attach measured text lines to eligible text-only block layout boxes using a caller-provided `TextShaper`. Mixed inline/block flow is deliberately not flattened; pixel text painting and screenshots remain future work. See [the implementation note](development/p1-text-lines-attached-to-block-layout.md).


### Interleaved inline-flow geometry

The optional shaping-backed layout path now exposes measured inline groups between represented block children and includes their height in the containing block's flow geometry. This is an incremental model; full CSS inline formatting and text painting are not yet implemented. See [the implementation note](development/p1-interleaved-inline-flow-groups.md).


### Text display-list commands

`Document.DisplayListWithTextShaper` and `Page.DisplayListWithTextShaper` add measured text fragments to the ordered display list while preserving inline/block paint order. A caller-provided `TextShaper` is required; glyph rasterization and PNG screenshots are still future work. See [the implementation note](development/p1-text-display-list-commands.md).


### First raster and PNG output

`RasterizeDisplayList` paints backgrounds and solid, dashed, dotted, and double borders; `EncodePNG` encodes the result, and `Page.ScreenshotPNG` exposes the first screenshot API. Text paint commands still require a glyph rasterizer. See [the implementation note](development/p2-first-raster-backend.md).


### Screenshot output

Use `Page.Screenshot()` to encode the current page using `RenderConfig.OutputFormat` (`FormatJPEG` by default, or `FormatPNG`). Use `Page.ScreenshotWithText(shaper, rasterizer)` when the display list includes text; pass matching shaping and glyph rasterization backends. JPEG quality is controlled by `WithJPEGQuality` and transparent pixels are flattened over white.


### Raster image input

`DecodeRasterImage(data)` decodes PNG, JPEG, and GIF image data after validating the declared dimensions against the raster pixel budget. GIF currently returns its first frame. A `PaintImage` display-list command accepts a decoded `image.Image`, an output rectangle, and an optional source crop rectangle; the raster backend applies nearest-neighbor scaling, clipping, and alpha compositing. HTML `<img>` and CSS image-resource discovery/loading are not yet connected to this low-level raster API.


### HTML image painting

Navigation already discovers and fetches HTML `img[src]` resources through the shared bounded resource loader. Successfully decoded PNG, JPEG, and GIF (first frame) images are now retained on the candidate document and emitted as `PaintImage` commands for supported block-layout image boxes. Inline images now expose atomic replaced-element boxes and decoded intrinsic sizing (including aspect-ratio preservation when one CSS dimension is auto, and single-axis HTML width/height attribute fallback when the image has not decoded). Full horizontal inline line-box placement/mixed text flow and CSS `background-image` URL loading are not yet implemented.
