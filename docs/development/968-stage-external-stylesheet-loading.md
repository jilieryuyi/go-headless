# Stage 968 — External stylesheet loading and cascade integration

## Goal

Load external stylesheets as part of the navigation candidate, reuse the page's shared resource loader and aggregate byte budget, and make their rules participate in the existing CSS cascade at the stylesheet's DOM position.

This stage deliberately builds on the current CSS subset. It does not claim complete CSSOM, media-query, import, or browser rendering conformance.

## Implemented

- [x] Resource discovery records active `link` elements whose whitespace-separated `rel` contains `stylesheet`, preserving the source DOM node and document order.
- [x] Skip disabled and alternate stylesheet links until a selected-style-set API exists.
- [x] Apply `all`/`screen` media filtering and viewport-aware `min/max/exact` width/height, orientation, and aspect-ratio feature queries using the page RenderConfig; unknown features fail closed.
- [x] Resolve relative stylesheet URLs against the final redirected document URL.
- [x] Fetch each stylesheet through the page-owned `ResourceFetcher`, sharing the navigation `ResourceBudget` and the configured per-resource limit.
- [x] Preserve redirect-final URL and response metadata; dispatch the existing `OnRequest` observer for stylesheet responses.
- [x] Parse stylesheet payloads through the `StylesheetProcessor` boundary, with the current CSS parser adapter.
- [x] Attach fetched stylesheet source to its original `link` node so cascade collection interleaves external links and embedded `style` elements in DOM order.
- [x] Keep all stylesheet state on the uncommitted candidate document. Fetch or parse errors abort the candidate; the previous active document remains installed.
- [x] Add a colocated integration regression for relative URLs, redirects, request observation, and external-versus-embedded cascade order.
- [x] Add a regression proving an HTTP failure loading an external stylesheet prevents the candidate document from committing.
- [x] Expand top-level CSS `@import` recursively from both external and embedded stylesheets using the containing stylesheet's final URL, shared navigation budget, and bounded depth/count.
- [x] Prevent import cycles and cache fetched imports while preserving duplicate import positions in the CSS cascade.
- [x] Verify a failed stylesheet navigation preserves the previously committed document and its title.

## Current policy and limitations

- Stylesheet fetch/parse failure currently fails the navigation candidate. This is an explicit initial policy, not a claim that it matches every browser's load-event behavior.
- Stylesheet responses are fetched sequentially in document order.
- The CSS parser is the repository's existing bounded subset. Unsupported rules remain unsupported.
- Full CSS media-query grammar, unmodeled media features, selected alternate stylesheet sets, CSS URL subresources, font loading, and CSSOM mutation are not implemented by this stage. `@import` uses the same viewport evaluator and has cycle/depth/count guards.
- The stylesheet processor parses rule models during navigation. The computed-style collector reuses those parsed rules and rebases their order at the stylesheet's DOM position.

## Validation status

- Regression tests are committed in `page_pipeline_test.go`, including redirect/cascade and failed-candidate preservation cases.
- Exact-head Linux, macOS, and Windows Actions run must complete before marking this stage verified.
- Run focused page-pipeline tests, full `CGO_ENABLED=0 go test ./...`, race-sensitive tests, and `CGO_ENABLED=0 go vet ./...`.

Implementation commits include `15348bdd2b23a34f615e95c10d560b7ef7d66da9` and `5483cebc476f5c9f4f2030d7fc72f447d4ef6bbf`; integration coverage is in `4bcef264a4b233b01c6f54ea1577fc5a174728ec` and `53bea3a2539881856d90cda091caa4315720c0a1`.


## Progress update — basic stylesheet activation filtering

- [x] Ignore `disabled` stylesheet links.
- [x] Ignore alternate stylesheets until a selected-style-set API exists.
- [x] Match the currently supported `all` and `screen` media types, including comma-separated alternatives.
- [x] Explicitly defer feature-query evaluation until a viewport/media model is available; add a regression for this limitation.
- [ ] Add viewport-aware feature queries and CSS `@import` fetching with cycle protection.


## Progress update — recursive CSS `@import`

- [x] Extract top-level `@import` URL/media metadata without network access in the CSS parser.
- [x] Resolve imports relative to the containing stylesheet's final URL.
- [x] Fetch imports through the shared resource loader and navigation-wide byte budget.
- [x] Apply imported CSS before the containing stylesheet rules.
- [x] Guard import depth and total fetch count; stop recursive cycles.
- [x] Cache fetched/expanded imports so duplicate references avoid duplicate HTTP requests while preserving each import's cascade position.
- [x] Test nested relative imports, imports from embedded `<style>` blocks, cycles, duplicate import positions, rule application, and shared budget enforcement.
- [ ] Validate the exact current head on Linux, macOS, and Windows; run race/vet and full CGO-disabled tests.


## Progress update — viewport-aware stylesheet activation

- [x] Reuse the page's configured viewport dimensions during stylesheet discovery.
- [x] Evaluate supported width/height, orientation, and aspect-ratio features for linked stylesheets and nested `@import` rules, including Media Queries Level 4 range syntax and CSS absolute/font-relative length units.
- [x] Support `only`/`not` modifiers and comma-separated alternatives within the bounded query grammar.
- [x] Keep unknown media features inactive until their environment inputs are modeled.
- [x] Add unit, discovery, and navigation regressions.
- [ ] Expand CSS media-query grammar and feature coverage; verify exact-head CI.
