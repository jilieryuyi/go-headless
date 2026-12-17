# Architecture

## Product boundary

go-headless is an independent, headless web engine written in Go. It does not embed or launch an existing browser engine. The project targets a useful, standards-oriented subset of the Web platform and expands compatibility through measurable milestones.

The initial implementation is deliberately smaller than a browser: it loads one HTTP(S) document and exposes a small read-only DOM inspection surface. It does not execute scripts, apply CSS, perform layout, or paint pixels yet.

## Layered architecture

```text
Public Go API
  Browser / Page / Frame / Context / Automation
                  |
Browser services
  Navigation / Network / Storage / Security / Scheduler
                  |
Web platform
  HTML parser -> DOM -> CSSOM -> JavaScript + Web APIs
                  |
Rendering
  Style calculation -> Layout -> Paint -> Raster -> Screenshot
```

### Package boundaries (target)

| Package | Responsibility |
| --- | --- |
| root package | Stable public Browser and Page API |
| internal/network | Requests, redirects, resource loading, cache |
| internal/html | HTML parsing and document construction |
| internal/dom | Nodes, mutation, traversal, events |
| internal/css | CSS tokenizer, parser, cascade, computed style |
| internal/js | Goja integration, realms, jobs, Web IDL bindings |
| internal/layout | Formatting contexts, sizing, flex and grid |
| internal/paint | Display lists, clipping, transforms, rasterization |
| internal/storage | Cookies and origin-scoped storage |
| internal/automation | Input dispatch, waits, screenshots, locators |

Internal packages are introduced only when there is a concrete implementation boundary. Avoid premature package proliferation.

## Key invariants

1. **Pure Go build:** core packages must compile with `CGO_ENABLED=0`.
2. **No hidden browser dependency:** never shell out to Chrome, Chromium, Firefox, or WebKit.
3. **Page isolation:** mutable document and JavaScript state belong to a page/frame, not to the shared Browser.
4. **Context cancellation:** network and long-running operations must honor `context.Context`.
5. **Bounded resource use:** network bodies, script execution, image dimensions, and task queues need explicit limits.
6. **Explicit support levels:** each feature is marked unsupported, partial, or implemented with tests.
7. **Standards as references:** behavior should be derived from WHATWG/W3C specifications and relevant web-platform-tests.

## Current implementation

- `Browser`: owns a reusable HTTP client and User-Agent configuration.
- `Page`: owns current navigation metadata and its Document.
- `Document`: wraps the HTML5-parsed node tree.
- `Element`: read-only element inspection handle.
- Navigation accepts only HTTP and HTTPS, limits document bodies to 16 MiB, follows the configured Go HTTP client's redirect policy, and parses non-2xx response bodies.
- Selectors currently support a tag name, `#id`, or `.class`; this is not a complete CSS selector engine.

## Security notes

This is an early engine, not a hardened sandbox. Applications processing untrusted URLs should supply a restricted HTTP client/transport, enforce destination allowlists, and apply process-level network isolation. Future resource loading must account for private IP ranges, DNS rebinding, redirects, CORS, origin boundaries, and per-page resource budgets.
