# Browser MVP Delivery Plan

> Status: active execution; rendering vertical slice implemented in source, local validation pending
> Baseline branch: `main`
> Baseline commit: `68c9386fa86d8e799505daad40e622515486f343`
> Baseline date: 2026-12-24
> Purpose: turn the current experimental engine into the first genuinely usable, screenshot-capable headless browser without expanding standards coverage indefinitely.

This document is an execution guide above the fine-grained stage log. It does not replace [the development roadmap](roadmap.md), [the architecture](architecture.md), or individual implementation-stage records. The roadmap remains the detailed implementation ledger; this document defines product outcomes, sequencing, and the gates that determine whether the browser is usable.

## 1. Product target

The next meaningful product target is **Browser MVP 1: load a representative page, lay it out, paint it, and return a real PNG screenshot through a stable Go API**.

A successful MVP must demonstrate one coherent end-to-end browser path:

```text
HTTP(S) navigation
  -> HTML parse and DOM
  -> load the page's required CSS / image resources
  -> execute the supported classic JavaScript subset
  -> compute styles
  -> layout text and boxes
  -> build a deterministic display list
  -> rasterize pixels
  -> encode PNG
  -> Page.Screenshot(...)
```

The first MVP is not intended to implement all of Chromium, all of CSS, or a production-grade security sandbox. It must, however, produce pixels from actual page content rather than merely expose DOM and geometry.

### Definition of “basic usable browser”

A caller can:

1. Create a browser with a deterministic viewport and resource limits.
2. Navigate to an HTTP or HTTPS page.
3. Wait for the implemented loading lifecycle to complete.
4. Inspect the DOM and computed/layout information.
5. Capture a PNG/JPEG screenshot for the supported paint subset; text rendering uses explicit matching font backends.
6. Re-run the same fixture and obtain deterministic output within documented tolerances.
7. Exercise a small automation surface for querying elements, clicking, typing, and waiting for observable conditions (not yet implemented).
8. Receive bounded, inspectable errors for failed navigation, resource limits, unsupported behavior, and rendering failures.

The MVP should be judged by this end-to-end behavior, not by the number of stages, commits, parser edge cases, or roadmap checkboxes.

## 2. Baseline: what exists and what does not

This is a qualitative baseline, not a percentage-complete claim.

### Implemented foundations

- Pure-Go engine direction; core is intended to build with `CGO_ENABLED=0`, without launching Chrome, Chromium, Firefox, or WebKit.
- Browser / Page API and HTTP(S) navigation.
- HTML5 parsing, DOM inspection and a growing set of mutation/query operations.
- Initial embedded and external CSS loading, selector matching, cascade and computed-style subset.
- Initial block-flow geometry, box model, dimensions, margins, and a growing set of margin-collapse/BFC cases.
- An in-tree pure-Go ECMAScript runtime for supported classic inline/external scripts and persistent page evaluation.
- A shared bounded resource loader for the main document, external stylesheets and recursive `@import`, classic scripts, and HTML `img[src]`; supported PNG/JPEG/GIF images are decoded, retained on the candidate document, and painted for supported block and atomic inline-image boxes.
- Text extraction, whitespace preprocessing, measured line construction, optional shaping-backed block/inline-flow integration, and ordered text display-list commands are implemented. `SFNTShaper` and a bitmap font backend provide concrete bounded paths; callers supply matching shaping/rasterization backends for text screenshots.
- An ordered display list, pure-Go rasterization for supported backgrounds, borders, text, and images, viewport clipping/alpha compositing, PNG/JPEG encoders, and `Page.Screenshot*` APIs are present. This is a bounded renderer, not complete browser painting or CSS layout.

### Critical missing product capability

- No stable locator/wait/click/text-input automation surface for callers.
- The text and inline formatting path remains optional and bounded; it is not a complete CSS inline formatting implementation (bidi, shaping substitutions/positioning, fallback, full line-box behavior, etc. remain incomplete).
- The renderer supports a defined subset; complete stacking contexts, transforms, filters, SVG/canvas, advanced compositing, and full CSS paint semantics remain out of scope.
- No compact representative page corpus with documented reference-browser comparisons has been established as the MVP acceptance gate.

The immediate product blocker has moved from the first rendering vertical slice to **basic interaction and representative end-to-end compatibility**. The screenshot APIs are implemented, but exact-revision local validation has not been run in this editing session.

### Important baseline caveat

Some roadmap checkboxes and milestone summaries may lag behind capabilities already present in source and architecture documents (for example, classic JavaScript execution and parts of external resource loading). Before starting a task, inspect the current implementation and tests. Update the roadmap status when verified; do not reimplement an existing capability merely because an older checkbox is unchecked.

## 3. Delivery sequence and priority

Work in the following order. P0–P3 have substantial source implementations; their exact-head local validation and end-to-end acceptance remain to be recorded. Continue with P4, while fixing only concrete rendering/resource defects exposed by focused tests or representative fixtures. Do not allow low-priority standards edge cases to displace product acceptance.

### P0 — Rendering contracts and a minimal display list

**Status: implemented in source; exact-head local validation pending.** The ordered display-list model is connected to layout and supports backgrounds, borders, text fragments, and replaced images.

Work:
- Define the display-list item model and coordinate conventions (CSS pixels, viewport origin, clipping bounds).
- Define paint order for the supported subset: canvas/page background, block backgrounds, borders, text runs, and replaced images.
- Define color, opacity policy for the initial subset, edge/border representation, and deterministic ordering.
- Make layout output feed the display-list builder through an explicit interface; avoid coupling raster code to DOM traversal.
- Add small golden fixtures for display-list structure and paint order.

Exit gate:
- A deterministic display list can be built from a page with nested blocks, backgrounds, borders, and text placeholders.
- Unsupported paint features are explicit rather than silently misrepresented.

### P1 — Text layout and font measurement

**Status: partially implemented in source; exact-head local validation pending.** Text extraction, whitespace normalization, measured line construction, optional block/inline-flow integration, and text paint commands exist. Full browser inline formatting and full shaping/font fallback remain incomplete.

Work:
- Introduce text runs and inline formatting contexts for the initial supported inline subset.
- Implement whitespace collapsing, line construction, wrapping, line height, text alignment, and basic vertical alignment in a deliberately bounded scope.
- Choose and document a pure-Go font discovery/embedding/measurement strategy compatible with CGO-disabled builds.
- Keep font metrics and glyph rasterization behind interfaces so a backend change does not rewrite layout.
- Add fixtures for mixed inline elements, long words, spaces, line breaks, nested spans, and common font sizes/weights.

Exit gate:
- Text produces stable line boxes and glyph positions at a fixed viewport.
- The same fixture yields stable line breaks and geometry across supported platforms, or documented platform tolerances where font availability requires them.

### P2 — First raster backend and PNG screenshot

**Status: implemented as a bounded renderer in source; exact-head local validation pending.** PNG/JPEG encoding, rasterization, image painting, and configured `Page.Screenshot()` APIs exist; text screenshots require caller-supplied matching shaper and rasterizer.

Work:
- Implement a pure-Go raster backend for the initial display-list primitives.
- Paint solid backgrounds, borders, and text; then add decoded raster images.
- Implement PNG encoding first. Keep JPEG as a follow-up once the pipeline is stable.
- Add viewport clipping, maximum output dimensions, allocation/byte limits, and context cancellation where applicable.
- Expose a small, explicit screenshot API (for example, `Page.Screenshot(ctx, options)`) with documented output semantics.
- Ensure screenshot calls operate on a consistent committed page/layout snapshot.

Exit gate:
- A local fixture page containing headings, paragraphs, links, backgrounds, borders, and a supported image produces a valid, non-empty PNG.
- Tests decode the PNG and assert dimensions, selected pixel regions, and deterministic output/hash where stable.
- `CGO_ENABLED=0 go test ./...` passes locally.

### P3 — Minimum page resource and lifecycle behavior

**Status: core resource-loading path implemented in source; exact-head local validation pending.** Main document, external stylesheets/imports, classic scripts, and HTML image resources use the shared bounded loader; resource readiness remains the explicitly supported navigation lifecycle, not full browser `load` semantics.

Work:
- Verify external stylesheet and image resource discovery, ordering, cancellation, and navigation-wide budgets.
- Add image decoding with explicit format and dimension limits; reject malformed/oversized inputs safely.
- Make the supported readiness contract explicit (do not claim full browser `load` semantics).
- Add a bounded wait/readiness primitive for navigation and rendering.
- Improve resource diagnostics so callers can identify failed URLs, status, and resource type without exposing unbounded bodies.

Exit gate:
- A fixture using external CSS and images produces the expected screenshot.
- Failed optional resources follow documented policy; cancellation and size limits terminate predictably.
- No partially committed navigation state leaks into screenshots.

### P4 — Minimum automation surface

**Status: in progress (selector wait, synthetic click, and bounded text filling implemented; local validation pending).** Existing `Document.QuerySelector` / `QuerySelectorAll` and `Element.Matches` / `Closest` remain the locator baseline. `Page.WaitForSelector(ctx, selector)` polls with context cancellation. `Page.Click(ctx, selector)` dispatches a bubbling, cancelable synthetic `click` event; it does not synthesize pointer input or perform default navigation/form actions. `Page.Fill(ctx, selector, value)` supports text/search/email/url/tel/password inputs and `textarea`, updates the exposed `value` property, then dispatches bubbling synthetic `input` and `change` events. Keyboard sequences, selection/caret, validation/sanitization, checkbox/radio/file/select controls, and native form submission are not emulated. Related tests are grouped in `document_test.go` and `page_test.go`; the new tests have not been run in this increment.

**Outcome:** callers can perform basic deterministic interactions, not just inspect a static document.

Work:
- Reuse the existing selector APIs as locators; add only ergonomic wrappers if an acceptance test demonstrates a real need.
- [x] Add `Page.WaitForSelector(ctx, selector)` with immediate lookup, bounded polling, and context cancellation.
- [x] Add `Page.Click(ctx, selector)` using the existing synthetic DOM event dispatcher; document that native pointer input/default actions are not simulated.
- [x] Add `Element.Value()` / `SetValue()` and `Page.Fill(ctx, selector, value)` for text/search/email/url/tel/password inputs and `textarea`.
- [x] Dispatch bubbling synthetic `input` then `change` events after filling.
- [ ] Extend supported controls only when explicit behavior and regression coverage are defined.
- Add basic scrolling/viewport capture behavior if required by the screenshot contract.
- Keep event dispatch and DOM mutation semantics explicit; do not imply full browser event compatibility.
- Add action diagnostics and deterministic tests.

Exit gate:
- A test can navigate, wait for a target, click or type, observe the resulting DOM/state, and capture a screenshot.
- Unsupported input types and event behaviors return documented results/errors.

### P5 — Representative compatibility and hardening

**Status: in progress.** A first compact end-to-end page corpus is now grouped in the existing `page_pipeline_test.go`. It covers article, documentation, landing-page, form, and image-heavy document shapes; all fixtures share an external stylesheet and classic script, verify committed DOM state, and exercise configured PNG screenshot dimensions and a CSS background pixel. The image-heavy case additionally checks both image resources are requested. The new corpus has not yet been run; user-reported full-suite success applies to the immediately preceding revision.

**Outcome:** the MVP is credible beyond hand-crafted unit fixtures.

Work:
- [x] Add a compact table-driven local fixture corpus covering article, documentation, simple landing page, form, and image-heavy page patterns in the existing `page_pipeline_test.go`.
- [ ] Run and refine the corpus against local reference-browser output; record supported-subset tolerances.
- Compare screenshots and geometry against a reference browser for the explicitly supported subset.
- Track each mismatch as one of: engine defect, unsupported feature, fixture/environment variance, or reference mismatch.
- Add regression tests for every fixed rendering defect.
- Review allocation bounds, network destination restrictions guidance, cancellation, malformed HTML/CSS/images, and deterministic failure behavior.
- Document supported/unsupported CSS, JavaScript, resource, and automation behavior.

Exit gate:
- The fixture corpus passes on the supported OS matrix with documented tolerances.
- No known critical crash, unbounded allocation, or silent blank screenshot remains.
- README accurately describes the MVP and its limitations.

## 4. Recommended implementation order inside the rendering vertical slice

Keep this dependency order:

1. Display-list contract and paint order.
2. Text metrics and inline line layout.
3. Solid-color fills and borders.
4. Text glyph rasterization.
5. PNG encoding and screenshot API.
6. Image decoding and painting.
7. Clipping and the remaining common paint primitives.
8. JPEG output and quality controls.
9. Automation waits and interactions.
10. Broader CSS/layout compatibility based on real fixture failures.

Do not start with transforms, filters, compositing, complex stacking contexts, full Flexbox/Grid, or full CSS conformance. Add these only when the MVP corpus demonstrates that they are necessary, and implement each as a bounded feature with acceptance tests.

## 5. Scope boundaries

### Required for MVP

- HTTP(S) navigation and bounded resource loading.
- HTML/DOM and a useful CSS subset.
- Supported classic JavaScript subset without claiming a complete browser runtime.
- Block and inline text layout sufficient for representative static pages.
- Display list, text/background/border painting, image decoding/painting.
- PNG screenshot API.
- Basic locator, wait, click, and text input operations.
- Deterministic fixtures, resource limits, cancellation, and clear diagnostics.

### Explicitly deferred unless a fixture proves otherwise

- Full CSS specification and complete selector support.
- Full Flexbox and Grid conformance.
- SVG rendering completeness, canvas/WebGL, video/audio playback.
- CSS transforms/filters/animations and advanced compositing.
- Full browser event loop, workers, service workers, modules, fetch/XHR compatibility.
- Full browser storage, cookie policy, navigation history, iframe isolation, CORS/security model.
- Accessibility tree and complete WebDriver/Playwright compatibility.
- Production-grade isolation for arbitrary hostile websites.

These are valid future product areas, but they must not block the first screenshot-capable MVP unless explicitly promoted into scope.

## 6. Engineering and validation rules

1. **No fake completion.** A configured option or public method stub is not a working capability. Verify the full observable path.
2. **Test the vertical slice.** Prefer one page that navigates, loads resources, lays out, paints, encodes, and can be inspected over dozens of disconnected edge-case tests.
3. **Keep pure-Go support.** Core rendering and encoding must remain compatible with `CGO_ENABLED=0`.
4. **Bound all untrusted inputs.** Bound document/resource/image dimensions, bytes, recursion, execution time, and output allocation.
5. **Keep stages independently testable.** Resource loading, style, layout, display list, raster, and encoding should expose narrow contracts.
6. **Record validation honestly.** Distinguish implementation committed, focused tests run, full local tests run, and CI verified. If local validation has not been run, mark it pending.
7. **Do not use CI queue state as a reason to stop implementation.** Continue focused work while recording exact validation status; never report pending checks as passing.
8. **Use reference browsers as an oracle, not as a runtime dependency.** Reference comparisons are for fixtures and expected behavior only.
9. **Promote real failures.** Expand scope when representative pages reveal a blocking issue; avoid speculative standards expansion.
10. **Update the roadmap.** Every completed capability must have a source/test-backed status update and a link to its stage record.

## 7. Progress reporting

Report progress by observable product gates, not a percentage inferred from stage or commit counts.

Use these gates:

| Gate | Observable result | Status at baseline |
| --- | --- | --- |
| G0 — Navigation | HTTP(S) page becomes a committed DOM | Implemented; local validation pending |
| G1 — Styled geometry | CSS subset produces deterministic block geometry | Partial; local validation pending |
| G2 — Text layout | Inline text becomes measured line boxes | Partial implementation; local validation pending |
| G3 — Display list | Page becomes an ordered set of paint commands | Implemented; local validation pending |
| G4 — Pixels | Display list becomes raster pixels | Bounded implementation; local validation pending |
| G5 — Screenshot | Public API returns a valid PNG | API/encoding implemented; end-to-end validation pending |
| G6 — Basic interaction | Locator/wait/click/type works for supported controls | Not implemented |
| G7 — MVP corpus | Representative fixtures pass with documented limits | Not established |

A gate is complete only when its acceptance test exists and passes on the exact code revision being reported.

## 8. Immediate next work

**P0 is implemented in source:** layout produces ordered background/border commands, while shaping-backed display lists interleave text fragments and replaced-image commands in paint order. Structural regressions are grouped in the existing module test files.

**P1 is partially implemented:** text extraction and whitespace processing feed `BuildTextLines()` through a caller-supplied `TextShaper`; measured lines attach to eligible block boxes and interleaved inline-flow groups. This is not full CSS inline layout; complete bidi, advanced OpenType shaping, font fallback, and all inline formatting rules remain deferred.

**P2/P3 have a bounded implementation:** `RasterizeDisplayListWithText` paints supported background/border/text/image commands with clipping and alpha composition; PNG/JPEG encoders and `Page.Screenshot()`, `Page.ScreenshotWithText()`, and format-specific variants are present. Navigation fetches and decodes supported HTML image resources through the shared bounded loader. Text screenshots require matching caller-provided shaping and glyph rasterization backends.

**P4 minimum automation surface — implemented:** `Page.WaitForSelector`, synthetic `Page.Click`, and bounded text-control `Page.Fill` are present, with grouped regression tests in existing files. The user reported `go test ./... -count=1 -v -timeout 300s` passing on the revision immediately before the current P5 fixture-corpus change. P4 implementation is therefore recorded as tested on that prior revision; the current P5 change remains unverified until a new local run is reported. CI results are ignored.

## 9. Source documents

- [Development roadmap](roadmap.md) — detailed staged checklist and validation ledger.
- [Architecture](architecture.md) — current module boundaries and data flow.
- [README](../README.md) — user-facing capabilities and limitations.


## Text layout integration increment

The shaping-backed line builder is now callable from block layout through `Document.LayoutWithTextShaper` and `Page.LayoutWithTextShaper`. Eligible text-only boxes expose measured lines on `LayoutBox.TextLines`, sized against their actual content width. Mixed inline/block groups remain a known gap; text geometry is not yet painted. See [the implementation record](../development/p1-text-lines-attached-to-block-layout.md).


## Interleaved inline-flow increment

Measured inline text is now represented as groups around block children in the optional shaping-backed layout path. Their heights contribute to parent flow geometry and later block descendants are displaced accordingly. Full CSS margin-collapse/height-constraint integration and text painting remain outstanding. See [the implementation record](../development/p1-interleaved-inline-flow-groups.md).


## Text display-list increment

`DisplayListWithTextShaper` now emits measured text fragments as ordered `PaintText` commands interleaved with block backgrounds, borders, and descendants. The existing `DisplayList` remains text-free. Rasterization and PNG encoding remain the next rendering milestones. See [the implementation record](../development/p1-text-display-list-commands.md).


## First raster and PNG increment

A first raster path now paints background and solid-border rectangles, clips to the viewport, composites alpha, and encodes PNG. `Page.ScreenshotPNG` exposes the path for text-free display lists. Glyph rasterization remains outstanding.


## P5 compatibility hardening update

- The user reported the full local command `go test ./... -count=1 -v -timeout 300s` passing on the previously committed revision. Per instruction, it was not repeated for this increment.
- Successful image HTTP responses with malformed or unsupported raster bytes now produce a non-fatal diagnostic through `Page.ResourceErrors()`; the page candidate can still commit.
- Regression coverage extends the existing image-resource test in `page_pipeline_test.go`, keeping related tests together.
- This new change is pending local verification. Next: test stylesheet/resource failure boundaries and record reference-browser screenshot comparisons and tolerances.


## P5 stylesheet transaction regression

The existing `page_pipeline_test.go` suite now covers a top-level external stylesheet returning HTTP 503 after a previously successful navigation. The test asserts that the candidate fails with a useful status diagnostic while the prior `Document` and status code remain committed and candidate DOM does not leak. This regression has been added but is pending user-run validation; no tests were run during this increment.
