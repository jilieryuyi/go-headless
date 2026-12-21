# Stage 976 — Script execution boundary input hardening

## Scope

Stage 975 moved inline script size checks to DOM source extraction. This stage hardens the entry contract around that path and verifies aggregate rejection at the actual navigation execution boundary.

## Changes

- `executeDocumentScripts` now rejects a nil context explicitly before calling context APIs or creating an execution timeout.
- Added an end-to-end unit-level regression with individually bounded inline scripts whose aggregate exceeds `maxTotalScriptBytes`. It verifies rejection occurs before JavaScript runtime initialization and before any execution is recorded.
- Added a nil-context regression for the public internal execution boundary.
- Existing execution planning remains an ordered plan. Its async/defer buckets are metadata only; actual event-loop scheduling and resumable HTML5 parser integration remain future work.

## Tests

Tests are colocated in `page_pipeline_test.go`:

- `TestExecuteDocumentScriptsRejectsAggregateInlineSourceBeforeRuntime`
- `TestExecuteDocumentScriptsRejectsNilContext`

## Status

Implementation and regressions committed. Focused/full tests, race, vet, CGO-disabled checks, and exact-head cross-platform CI remain pending.
