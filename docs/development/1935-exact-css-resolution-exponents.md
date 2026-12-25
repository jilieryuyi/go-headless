# Stage 1935 — Exact CSS resolution exponent handling (2026-12-23)

- [x] Parse resolution dimensions as exact rational values before unit conversion.
- [x] Preserve valid positive decimal exponents that underflow or overflow float64; range ordering and zero checks now use exact values.
- [x] Remove the redundant floating-point dpcm tolerance shortcut; retain the established dpcm compatibility window using rational arithmetic only.
- [x] Add underflow/overflow exponent regressions to `TestCSSViewportResolutionNegativeRange` in the existing `page_pipeline_test.go`.
- [x] Reuse existing test file; no additional test file.
- [ ] Await user local focused and full-suite test output; no Go tests were run during remote editing.
- [x] Ignore CI completely.

**Progress:** Implementation and regression coverage committed; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportResolutionNegativeRange$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
