# Stage 1729 — case-insensitive CSS media types and modifiers

## Scope

Verify that CSS media type keywords and query modifiers are matched without regard to ASCII letter casing, and that `not` continues to negate the complete media-type-and-feature condition.

## Changes

- Extended the existing `TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers` table in `page_pipeline_test.go`.
- Added uppercase and mixed-case `screen` / `all` cases.
- Added uppercase `only` / `not` cases, including positive and negative viewport-feature conjunctions.
- No production code changes and no new test file.

## Status

Committed directly to `main`. Implementation and regression cases are complete; local verification is pending. CI is ignored as requested.

## Validation

```powershell
go test . -run '^TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
