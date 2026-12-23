# Stage 1800 — User-preference media filtering for CSS imports

## Goal

Ensure CSS `@import` media conditions use the same deterministic user-preference baseline as linked stylesheet discovery and do not fetch imports whose media conditions do not match.

## Implementation

- Extended the existing `TestNavigateCSSImportMediaUsesViewport` in `page_pipeline_test.go`.
- Added matching imports for `prefers-reduced-motion: no-preference`, `prefers-color-scheme: light`, and `prefers-reduced-transparency: no-preference`.
- Added a non-matching `prefers-reduced-data: reduce` import.
- Asserted both imported stylesheet contents and HTTP request counts, so excluded imports must not be fetched.
- Kept the regression in the existing page-pipeline test file; no new test file.

## Progress

- [x] Add preference-based `@import` fixtures.
- [x] Assert matching imports are loaded.
- [x] Assert non-matching imports are not requested.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

PowerShell:

```powershell
go test . -run '^TestNavigateCSSImportMediaUsesViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
