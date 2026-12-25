# Stage 1932 — CSS numeric-token forms in viewport media ranges (2026-12-23)

- [x] Extend the existing `TestCSSViewportRangeComparisonOperandOrder` table with explicit positive signs, fractional significands, exponent notation, and unitless-zero range operands.
- [x] Add malformed numeric controls for a missing significand, incomplete exponent, and repeated decimal point.
- [x] Cover feature-first and value-first operand positions; retain all cases in `page_pipeline_test.go` without adding test files.
- [ ] Await user local focused and full-suite test output; no Go tests were run during remote editing.
- [x] Ignore all CI results completely.

**Progress:** regression coverage 100%; implementation unchanged; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeComparisonOperandOrder$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
