# Stage 970 — Navigation-owned HTML document parser boundary

## Goal

Create a stable seam between navigation orchestration and HTML5 document tree construction. This prepares the navigation pipeline for a future incremental parser coordinator without replacing browser-grade HTML parsing with a token-only approximation.

## Implementation

- Added the `HTMLDocumentParser` contract with a context-aware `Parse` method.
- Added `HTMLDocumentParserFunc` for lightweight custom implementations and tests.
- Added `html5DocumentParser` as the default adapter over the existing `parseDocument` / `x/net/html.Parse` implementation.
- Navigation now delegates document construction through `pagePipeline.documentParser`, falling back to the HTML5 adapter if a custom pipeline leaves it unset.
- The default adapter checks cancellation before and after tree construction. The context contract allows a future incremental implementation to interrupt work while parsing; the current `x/net/html.Parse` call itself is not interruptible once started.

## Regression coverage

- `TestNavigateUsesConfiguredHTMLDocumentParser` proves navigation invokes the configured parser and commits its returned DOM.
- `TestHTML5DocumentParserHonorsCancellationBeforeTreeConstruction` verifies pre-canceled work is rejected before parsing.
- Tests remain consolidated in `page_pipeline_test.go`.

## Explicit non-goals / remaining work

This stage does not implement incremental HTML5 tree construction, parser pause/resume, parser-blocking script execution, async completion scheduling, or defer-after-parse execution. The existing HTML5 tree builder remains authoritative. Those semantics require a parser integration that exposes tree-builder progress while preserving HTML5 insertion modes, foster parenting, raw-text handling, and error recovery.

## Status

Implementation and colocated tests committed. Formatting, focused/full Go tests, race, vet, CGO-disabled validation, and Linux/macOS/Windows CI remain pending.
