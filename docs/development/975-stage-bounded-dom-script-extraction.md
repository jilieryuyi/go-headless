# Stage 975 — Bounded DOM script source extraction

## Problem

The navigation execution path previously walked the completed DOM and called `textContent` for every classic script. That built a complete string before the existing execution-time size checks ran, so the discovery stage could allocate oversized inline source unnecessarily.

## Implementation

- Added `boundedScriptTextContent`, which walks text nodes and appends each node only while the per-script and remaining document-wide inline byte budgets permit it.
- Changed `executeDocumentScripts` to use bounded extraction for classic inline scripts and to leave external-script fallback text uncopied.
- Return extraction errors before initializing the JavaScript runtime or executing any script.
- Preserve the HTML5 DOM as the authoritative source of script nodes and text; this stage does not change script scheduling or parser-blocking timing.

## Regression coverage

- `TestBoundedScriptTextContentEnforcesPerScriptLimit` rejects a script above `maxScriptBytes`.
- `TestBoundedScriptTextContentEnforcesAggregateLimit` accepts individually bounded scripts until the aggregate budget is exhausted, then rejects the next script.
- `TestBoundedScriptTextContentPreservesTextAndCountsBytes` checks source text and byte accounting.
- `TestExecuteDocumentScriptsRejectsOversizedInlineSourceBeforeRuntime` verifies the real navigation execution path rejects oversized inline source before runtime initialization or execution recording.
- Tests remain consolidated in `page_pipeline_test.go`.

## Status

Implementation and colocated regressions committed. Focused/full tests, race, vet, CGO-disabled checks, and Linux/macOS/Windows CI remain pending.
