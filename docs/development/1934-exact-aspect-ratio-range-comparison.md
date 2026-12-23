# Stage 1934 — Exact rational comparison for CSS aspect-ratio ranges (2026-12-23)

- [x] Replace float/tolerance comparisons in MQ4 aspect-ratio range expressions with exact rational comparison for feature-first, value-first, and chained forms.
- [x] Preserve legacy colon-form ratio compatibility behavior; only range-expression evaluation uses the new exact helper.
- [x] Add adjacent-decimal equality/order regressions and exponent-form ratio coverage to the existing `TestCSSViewportRangeComparisonOperandOrder` table.
- [x] Keep all tests in `page_pipeline_test.go`; no new test file.
- [ ] Await user local focused and full-suite test output; no Go tests were run during remote editing.
- [x] Ignore all CI results completely.

**Progress:** Implementation and regression coverage committed; local validation pending.

PowerShell verification:

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeComparisonOperandOrder$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```


**Compatibility correction:** User-reported regression showed that the decimal single-number ratio `1.3333333333333333` must retain the existing repeating-ratio equality behavior for a 4:3 viewport. Range equality now uses a narrowly bounded relative rational tolerance (`5e-17`) only for `=`; `<`, `<=`, `>`, and `>=` remain exact. Adjacent decimal values on either side remain unequal. Awaiting user retest.
