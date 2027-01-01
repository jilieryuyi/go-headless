# Stage 1804 — Escaped CSS viewport media-feature identifiers

## Goal

Treat supported viewport media-feature names as CSS identifiers and decode valid escapes before feature recognition, including boolean and colon forms.

## Implementation

- Decode escaped identifiers in boolean media-feature forms.
- Decode the feature-name token before matching colon-form media features.
- Apply the same normalization in syntax validation, matching, and runtime-value availability checks.
- Preserve existing behavior for unknown features and invalid escapes.
- Extend the existing nested viewport media-query regression table in `page_pipeline_test.go`; no new test file.

## Progress

- [x] Decode escaped boolean feature names.
- [x] Decode escaped colon-form feature names.
- [x] Cover matching and non-matching viewport boundaries.
- [x] Record Stage 1803 full-suite pass reported by the user.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after this stage.
- [x] Commit directly to `main`; CI ignored.

## Verification

User-reported validation: `go test ./... -count=1 -v -timeout 300s` — all tests passed (2026-12-23).

```powershell
go test . -run '^TestCSSViewportMediaTypeWithNestedConditions$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
