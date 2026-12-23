# Stage 1804 — Canonical CSS import cache after redirects

## Goal

Reuse an already-expanded canonical stylesheet when a different CSS import URL redirects to the same final URL.

## Implementation

- Updated `expandStylesheetImports` to check the final response URL against the navigation-scoped import cache after the ancestor-cycle check.
- When a canonical expansion exists, associate the new request alias with that expansion and reuse it without parsing the stylesheet or traversing nested imports again.
- The alias request itself is still required because its redirect target is not known before fetching.
- Added `TestNavigateReusesCanonicalCSSImportExpansionAfterRedirects` to the existing `page_pipeline_test.go`.
- The test covers two aliases redirecting to one canonical stylesheet, a nested import, request counts, and computed cascade declarations.

## Progress

- [x] Reuse canonical cached expansion after redirect resolution.
- [x] Preserve redirect alias mapping and ancestor cycle handling.
- [x] Cover nested import reuse and cascade behavior.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

```powershell
go test . -run '^TestNavigate(ReusesCanonicalCSSImportExpansionAfterRedirects|SharesCSSImportCacheAcrossTopLevelStylesheets)$' -count=20 -v -timeout 300s
go test ./... -count=1 -v -timeout 300s
```
