# Architecture

## Product boundary

go-headless is an independent, headless web engine written in Go. The immediate goal is static HTML/CSS parsing, style calculation, layout, and rendering without JavaScript.

The current implementation is experimental: HTTP(S) loading, HTML5 parsing, basic DOM inspection, and an initial embedded/inline CSS cascade subset. It does not yet perform layout, paint pixels, or execute scripts.

## Static rendering pipeline

```text
Navigation -> HTML5 parser -> DOM tree
                         CSS sources
                              |
                         CSS parser
                              |
                       Selector matching
                              |
                    Cascade / inheritance
                              |
                       Computed styles
                              |
                       Layout (next)
                              |
                      Display list / Paint
                              |
                    Pure-Go raster / PNG
```

## Layer boundaries

| Area | Responsibility |
| --- | --- |
| Public API | Browser, Page, Document, computed-style inspection |
| HTML / DOM | Parsing, nodes, traversal, mutation |
| CSS | Tokenization, stylesheet parsing, selectors, cascade, computed values |
| Layout | Viewport, box model, block/inline formatting, flex/grid |
| Paint | Display list, text/images, clipping, rasterization |
| Network | Navigation and resource-loading policy |

Introduce internal packages only when stable boundaries exist; avoid premature package proliferation.

## Current implementation

- Browser and Page provide HTTP(S) navigation with context cancellation.
- HTML documents use the HTML5 parser.
- Document exposes title, text, serialization, and basic tag/ID/class lookup.
- CSS parses embedded `<style>` blocks and inline `style` attributes.
- The initial selector subset supports type, universal, ID, class, compound, descendant, and selector-list forms.
- Cascade supports specificity, source order, `!important`, default display values, and common inherited text properties.
- This is not a complete CSS Syntax, Selectors, or Cascading implementation.
- No layout engine, paint pipeline, screenshot API, or JavaScript runtime exists yet.

## Invariants

1. Core code builds with `CGO_ENABLED=0`.
2. Never launch or embed Chrome, Chromium, Firefox, or WebKit.
3. Mutable document/style state belongs to a page.
4. Network and long-running operations honor context cancellation.
5. Bound document, resource, image, and layout allocations.
6. Document unsupported standards features explicitly.
7. Use WHATWG/W3C specifications and web-platform-tests as references.

## Security

This is experimental software, not a hardened sandbox. Applications processing untrusted URLs must supply a restricted HTTP transport, enforce destination allowlists, and apply network isolation. Future stylesheet/image/font loading must defend against private-network access, redirects, DNS rebinding, and resource exhaustion.
