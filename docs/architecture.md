# Architecture

## Product boundary

go-headless is an independent, headless web engine written in Go. The immediate goal is static HTML/CSS parsing, style calculation, layout, and rendering without JavaScript.

The current implementation is experimental: HTTP(S) loading, HTML5 parsing, basic DOM inspection, an initial embedded/inline CSS cascade subset, and an early block-flow geometry pass. It does not yet paint pixels or execute scripts.

## Rendering configuration

- Default viewport: 2560x1440 CSS pixels (2K/QHD, 16:9), independent of host display hardware.
- Default encoded output: JPEG, quality 90.
- Supported configured output formats: JPEG and PNG.
- Browser options configure viewport dimensions, output format, and JPEG quality. Each new Page receives a value copy of the browser defaults.
- The initial block-flow layout API supports px/percentage width, signed px margins, normal-flow auto-width and horizontal auto-margin resolution, min/max width constraints, basic box-model edges, and border-box conversion. Percentage heights resolve only when the containing block has a definite height; pixel/percentage min/max-height constraints and border-box conversion are supported. Adjoining vertical margins collapse for adjacent in-flow block siblings; parent/child edge collapsing, empty-block collapsing, and BFC boundaries remain unsupported. Pixel painting and image encoding are not implemented yet.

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
