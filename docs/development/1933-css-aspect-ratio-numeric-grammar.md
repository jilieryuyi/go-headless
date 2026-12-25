# Stage 1933 — CSS aspect-ratio numeric grammar in media ranges (2026-12-23)

- [x] Extend the existing `TestCSSViewportRangeComparisonOperandOrder` table for single-number ratios with an implicit denominator.
- [x] Cover exponent notation, explicit positive signs, zero numerator, zero denominator, negative numerator, and repeated separators.
- [x] Keep all regressions in `page_pipeline_test.go`; no new test file and no production parser change.
- [ ] Await user local focused and full-suite test output; no Go tests were run during remote editing.
- [x] Ignore all CI results completely.

**Progress:** Ratio grammar regression cases added; implementation unchanged; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeComparisonOperandOrder$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
