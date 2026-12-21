# Stage 971 — Cancellation-aware HTML5 parser input

## Goal

Make the default HTML5 document parser observe navigation cancellation while it consumes the input stream, without changing the HTML5 tree builder.

## Implementation

- Added a small context-aware `io.Reader` adapter used only by `html5DocumentParser`.
- The adapter checks `ctx.Err()` before every underlying read, allowing cancellation to stop a parser that is requesting more document bytes.
- The parser retains the existing `parseDocument` / `x/net/html.Parse` path; no replacement tokenizer or simplified tree builder was introduced.

## Regression coverage

- Added `TestHTML5DocumentParserHonorsCancellationDuringTreeConstruction`, which cancels after the first input chunk and verifies the parse returns `context.Canceled`.
- Kept this test in `page_pipeline_test.go` with the Stage 970 parser-boundary tests.

## Limitations

The adapter cannot interrupt an underlying `Read` implementation that blocks indefinitely and does not itself observe the context. Production navigation currently parses an in-memory document body, so reads are non-blocking. This stage does not provide incremental tree construction, parser pause/resume, or parser-blocking script execution.

## Status

Implementation and colocated regression committed. Focused/full tests, race, vet, CGO-disabled checks, and Linux/macOS/Windows CI remain pending.
