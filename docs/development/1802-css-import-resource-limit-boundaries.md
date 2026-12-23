# Stage 1802 — CSS import resource-limit boundary coverage

## Goal

Verify that CSS import depth and count limits reject values beyond the configured limits without rejecting the exact permitted boundary.

## Implementation

- Extended the existing `TestNavigateCSSImportFailuresAndLimits` in `page_pipeline_test.go`.
- Added a successful chain containing exactly `maxCSSImportDepth` imported stylesheets.
- Added a successful stylesheet containing exactly `maxCSSImportCount` distinct imports.
- Asserted the exact number of HTTP stylesheet requests for both boundary cases.
- Retained the existing over-limit failure cases; no new test file.

## Progress

- [x] Add exact maximum-depth acceptance coverage.
- [x] Add exact maximum-count acceptance coverage.
- [x] Assert request counts at both boundaries.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

PowerShell:

```powershell
go test . -run '^TestNavigateCSSImportFailuresAndLimits$' -count=20 -v -timeout 300s
go test ./... -count=1 -v -timeout 300s
```
