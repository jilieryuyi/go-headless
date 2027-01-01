# Stage 1944 — CSS viewport length-unit normalization boundaries (2026-12-23)

- [x] Record the user's successful `go test ./... -count=1 -v -timeout 300s` result; Stage 1943 is locally verified.
- [x] Extend the existing `TestCSSViewportRangeLengthEquivalentUnitEquality` group with uppercase CSS length-unit spellings.
- [x] Cover escaped px, rem, and em unit identifiers, including value-first range operands.
- [x] Verify strict and inclusive comparison behavior at an escaped-unit equality boundary.
- [x] Add a near-but-distinct uppercase-unit negative control.
- [x] Keep all cases in `page_pipeline_test.go`; no new test file.
- [ ] Await the user's local focused and full-suite test result; no Go tests were run during this GitHub editing session.
- [x] Work directly on `main`; ignore CI completely.

**Progress:** Regression coverage added; production implementation unchanged pending test evidence; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeLengthEquivalentUnitEquality$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
