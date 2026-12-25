# Stage 1805 — Escaped identifiers in viewport range queries

## Goal

Recognize CSS-escaped viewport feature names in Media Queries Level 4 comparison syntax, including forward, reversed, and chained range forms.

## Implementation

- Tokenize range expressions without treating the optional whitespace terminator of a hexadecimal CSS escape as a token separator.
- Decode escaped feature identifiers in either operand position for three-token comparisons.
- Decode the central feature identifier in five-token chained comparisons.
- Reuse normalized expressions in syntax validation, matching, and runtime-value availability checks.
- Extend the existing nested viewport media-query regression table in `page_pipeline_test.go`; no new test file.

## Progress

- [x] Record Stage 1804 full-suite pass reported by the user.
- [x] Decode escaped feature identifiers in forward range comparisons.
- [x] Decode escaped feature identifiers in reversed range comparisons.
- [x] Decode escaped feature identifiers in chained range comparisons.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after this stage.
- [x] Commit directly to `main`; CI ignored.

## Verification

User-reported validation: `go test ./... -count=1 -v -timeout 300s` — all tests passed (2026-12-23).

```powershell
go test . -run '^TestCSSViewportMediaTypeWithNestedConditions$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
