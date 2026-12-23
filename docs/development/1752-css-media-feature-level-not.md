# Stage 1752 — Feature-level `not` in CSS media conditions

## Problem

The evaluator treated every leading `not` as a query-level modifier. Media Queries Level 4 also permits feature-level negation in the standalone form `not (min-width: 600px)`.

## Change

- Detect feature-level negation when `not` is followed by a parenthesized feature condition.
- Accept it as a standalone media condition.
- Reject an appended top-level `and` condition after feature-level `not`, rather than assigning unsupported precedence.
- Keep query-level `not screen` semantics unchanged.
- Keep unsupported or unavailable feature conditions fail-closed under negation.

## Regression coverage

Extend the existing `TestStylesheetMediaAppliesForViewport` table in `page_pipeline_test.go` with standalone negation, malformed conjunction, and unavailable-viewport cases. No new test file.

## Status

Implementation committed directly to `main`; user reported the full local test suite passed after this stage's changes. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
