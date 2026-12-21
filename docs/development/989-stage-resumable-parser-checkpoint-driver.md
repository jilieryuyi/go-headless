# Stage 989 — Resumable parser checkpoint driver

## Goal

Connect the resumable HTML5 parser session to per-script resource checkpoints. A parser-blocking classic script must be handed to the navigation owner after its closing tag is consumed and before the parser reads further input.

## Implementation

- `ScriptRecord` now retains its originating HTML node as internal identity metadata. This allows a live parser pause to be matched to exactly one discovered script without relying on script ordinal assumptions.
- Added `runParserBlockingScriptSession`, which repeatedly calls `HTMLDocumentParserSession.NextScript`, discovers resources from the live document snapshot, resolves the checkpoint for the exact yielded node, and invokes a navigation-owned handler before resuming the same session.
- The driver uses the configured viewport dimensions when evaluating preceding stylesheet applicability.
- Async, defer, module, unsupported, and inert scripts are not dispatched to the parser-blocking handler.
- Context cancellation is checked before advancing the parser and again before invoking the handler. Handler errors stop the driver without advancing to later scripts.
- No fetches or JavaScript execution are hidden inside this coordinator. The handler owns resource I/O, status validation, byte budgets, stylesheet imports, runtime execution, and candidate bookkeeping.

## Regression coverage

Tests remain grouped in `page_pipeline_test.go`:

- Verify handlers see only preceding stylesheets at each pause.
- Verify external and inline script records are associated with the correct yielded DOM node.
- Verify async scripts are skipped, the callback runs before content after the yielded script is consumed, and parsing resumes through the rest of the document.
- Verify a handler error stops the session before a later script is dispatched.

## Remaining integration

- The default `Page.Navigate` path still uses whole-document `Parse`, whole-document stylesheet loading, then script execution. This stage provides the parser-pause driver but does not yet switch navigation to it.
- Next, add the candidate-owned handler that loads checkpoint stylesheets (including imports) through the existing `ResourceFetcher` and shared `ResourceBudget`, fetches external classic script source, initializes one JS runtime/DOM bridge, and executes inline/external code at each pause.
- Preserve custom `HTMLDocumentParser` compatibility: use `ResumableHTMLDocumentParser` when implemented and retain a deliberate fallback for non-resumable parser implementations.
- Keep images and non-blocking script queues separate; do not accidentally fetch every discovered resource at each parser pause.

## Acceptance criteria

- [x] Associate discovered script records with their source DOM node.
- [x] Advance a single parser session and dispatch each parser-blocking classic script before resuming.
- [x] Resolve preceding stylesheets using the configured viewport.
- [x] Skip non-parser-blocking scripts and stop on cancellation/handler errors.
- [x] Add colocated regression tests for pause/resume order and error propagation.
- [ ] Wire the driver into `Page.Navigate` and implement candidate-owned CSS/script preparation.
- [ ] Validate focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.

## Validation status

Changes are committed directly to `main`. Exact-head CI is queued; no test result is claimed.
