# Stage 972 — Cancellation-aware incremental script token scanning

## Goal

Make the existing incremental classic-script token discovery primitive cancellable without changing its compatibility entry point or claiming that tokenization is equivalent to HTML5 DOM tree construction.

## Implementation

- Added `scanHTMLScriptTokensContext(ctx, reader, visit)`.
- Retained `scanHTMLScriptTokens(reader, visit)` as a compatibility wrapper using `context.Background()`.
- Reject nil contexts, readers, and visitors; return pre-existing cancellation before starting tokenization.
- Use the shared context-aware reader and check cancellation between tokenizer steps so cancellation is observed even while buffered tokens remain.

## Regression coverage

- `TestScanHTMLScriptTokensContextRejectsPreCanceledContext` verifies cancellation before the first token.
- `TestScanHTMLScriptTokensContextStopsAfterCancellation` cancels during the first input read and verifies discovery stops without visiting a later script.
- Tests remain consolidated in `page_pipeline_test.go`.

## Architectural boundary

The scanner still reports completed classic script tokens; it does not construct a DOM, expose HTML5 insertion modes, or pause/resume the `x/net/html` Tree Builder. The standard HTML5 parser remains authoritative for navigation. Parser-blocking, async, and defer execution timing remain future work.

## Status

Implementation and colocated regressions committed. Focused/full tests, race, vet, CGO-disabled checks, and Linux/macOS/Windows CI remain pending.
