# Stage 1906 — Cover escaped media types and query modifiers

**Status: regression coverage committed; focused verification pending.**

## Completed verification from prior stages

The user reported that `go test ./... -count=1 -v -timeout 300s` passed on 2026-12-23. This confirms the Stage 1904 escaped boolean feature/range escape changes and Stage 1905 stage-isolation assertions pass together. Both stages are now marked verified.

## Scope

Media type names and the `not` / `only` query modifiers are CSS identifiers. The current implementation decodes them before classification. Stage 1906 adds regression coverage for:

- escaped `screen`, `print`, and `all` media types;
- escaped `only` and `not` modifiers;
- negation behavior for matching and non-matching media types;
- an escaped media type combined with a viewport feature.

All cases are added to the existing `TestCSSViewportMediaListModifierCombinations` table in `page_pipeline_test.go`. No new test file is created.

## Verification

```powershell
git pull origin main
go test . -run '^TestCSSViewportMediaListModifierCombinations$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI is ignored per project instructions. Stage 1906 remains pending until local test output is reported.
