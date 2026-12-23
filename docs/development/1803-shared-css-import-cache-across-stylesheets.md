# Stage 1803 — Shared CSS import cache across top-level stylesheets

## Goal

Verify that the navigation-scoped CSS import cache is shared by separate top-level stylesheets, preventing duplicate fetches without removing repeated cascade contributions.

## Implementation

- Added `TestNavigateSharesCSSImportCacheAcrossTopLevelStylesheets` to the existing `page_pipeline_test.go`.
- Two external stylesheets import the same absolute URL.
- The test asserts that the shared resource is fetched once.
- The test also verifies that the imported rule contributes to computed style while each parent stylesheet's own declarations remain active.
- No new test file.

## Progress

- [x] Cover shared imports across two top-level stylesheets.
- [x] Assert a single network fetch for the shared URL.
- [x] Assert cascade contributions remain effective.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

```powershell
go test . -run '^TestNavigateSharesCSSImportCacheAcrossTopLevelStylesheets$' -count=20 -v -timeout 300s
go test ./... -count=1 -v -timeout 300s
```
