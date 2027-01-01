# Stage 1943 — CSS resolution equivalent-unit normalization (2026-12-23)

- [x] Record the user's successful `go test ./... -count=1 -v -timeout 300s` result; Stage 1942 is locally verified.
- [x] Extend the existing `TestCSSViewportRangeResolutionEquivalentUnitEquality` group with uppercase dppx/dpi/dpcm unit spellings.
- [x] Cover escaped unit identifiers for dppx, dpi, and dpcm in both operand orders and strict/inclusive equality boundaries.
- [x] Add a negative control for a non-equivalent uppercase DPI value.
- [x] Keep all tests in `page_pipeline_test.go`; no new test file.
- [ ] Await the user's local focused and full-suite test result; no Go tests were run during this GitHub editing session.
- [x] Work directly on `main`; ignore CI completely.

**Progress:** Regression coverage added; production implementation unchanged pending test evidence; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeResolutionEquivalentUnitEquality$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
