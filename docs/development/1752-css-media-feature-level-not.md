# Stage 1752 — Feature-level `not` in CSS media conditions

## Problem

The evaluator treated every leading `not` as a query-level modifier. Media Queries Level 4 also permits feature-level negation, such as `not (min-width: 600px)`. When followed by `and`, only the first feature is negated.

## Change

- Detect feature-level negation when `not` is followed by a parenthesized feature condition.
- Negate only the first feature result.
- Keep query-level `not screen` semantics unchanged.
- Keep unsupported or unavailable feature conditions fail-closed under negation.

## Regression coverage

Extend the existing `TestStylesheetMediaAppliesForViewport` table in `page_pipeline_test.go` with simple negation, conjunction-precedence, and unavailable-viewport cases. No new test file.

## Status

Implementation committed directly to `main`; local verification pending. CI ignored.

## Validation

```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
