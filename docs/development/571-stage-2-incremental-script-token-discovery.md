# Stage 571 — Incremental script token discovery

**Status: TOKEN SCANNER AND UNIT TESTS COMMITTED; DOM BUILDER INTEGRATION PENDING**

## Work

- [x] Add a tokenizer-based scanner that discovers classic script start/end tokens without waiting for a completed DOM.
- [x] Capture inline source, external `src`, scheduling attributes, and document order.
- [x] Treat the self-closing flag as non-terminating for HTML `script` elements, matching HTML parsing behavior.
- [x] Propagate visitor cancellation/errors immediately.
- [x] Add consolidated tests for inline, async, defer, order, and unterminated script input in `page_pipeline_test.go`.
- [ ] Integrate token discovery with incremental DOM tree construction.
- [ ] Pause token consumption at parser-blocking script tokens, fetch/execute, then resume.
- [ ] Keep DOM tree repair/insertion modes consistent with HTML5 parsing; a scanner alone is not a replacement for the HTML tree builder.
- [ ] Add navigation-level tests and run focused/full tests, race, vet, and cross-platform CI.

## Behavior boundary

`scanHTMLScriptTokens` is a discovery primitive only. It reads the input incrementally and reports completed script elements, but it does not construct the document tree, execute scripts, or pause the active `x/net/html` parser. Navigation continues using `xhtml.Parse` until a compatible incremental tree-building strategy is implemented. This avoids claiming browser parser-blocking semantics prematurely.

Tests remain in `page_pipeline_test.go` to keep related pipeline coverage together.
