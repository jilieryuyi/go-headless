# Stage 1801 — Nested CSS import preference propagation

## Goal

Verify that viewport and user-preference media conditions continue to be applied when an imported stylesheet itself contains further `@import` rules.

## Implementation

- Extended the existing `TestNavigateCSSImportMediaUsesViewport` HTTP fixture in `page_pipeline_test.go`.
- Added a nested import matching `prefers-reduced-motion: no-preference`.
- Added a nested import not matching `prefers-reduced-data: reduce`.
- Asserted nested imported content is present and the excluded nested resource is never requested.
- Reused the existing test; no new test file.

## Progress

- [x] Add nested matching and non-matching import fixtures.
- [x] Assert recursive import content and request behavior.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

PowerShell:

```powershell
go test . -run '^TestNavigateCSSImportMediaUsesViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
