# Stage 1942 — CSS resolution dimension-token rejection boundaries (2026-12-23)

- [x] Record the user's successful `go test ./... -count=1 -v -timeout 300s` result; Stage 1941 is locally verified.
- [x] Extend the existing `TestCSSViewportResolutionNegativeRange` table with malformed resolution suffixes, missing units, incomplete exponents, malformed significands, and escaped identifiers with trailing identifier characters.
- [x] Keep all cases in `page_pipeline_test.go`; no new test file.
- [ ] Await the user's local focused and full-suite test result; no Go tests were run during this GitHub editing session.
- [x] Work directly on `main`; ignore CI completely.

**Progress:** Regression coverage added; implementation unchanged pending evidence of a production defect; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportResolutionNegativeRange$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
