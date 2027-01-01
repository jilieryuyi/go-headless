# Stage 1945 — CSS absolute length conversion and numeric boundaries (2026-12-23)

- [x] Record the user's successful `go test ./... -count=1 -v -timeout 300s` result; Stage 1944 is locally verified.
- [x] Extend the existing `TestCSSViewportRangeLengthEquivalentUnitEquality` group with exact q, mm, cm, pt, and pc conversions to CSS pixels.
- [x] Cover scientific-notation lengths, signed significands, uppercase exponent/unit spelling, and a near-but-distinct negative case.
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


## Follow-up correction

- [x] Correct the escaped `em` equality fixture from `800em` to `50em` for an 800px viewport. The implementation correctly converts `1em` to `16px`; `800em` is therefore 12,800px and must not match an 800px viewport.
- [x] Keep this as a test-fixture correction; no production-code change is warranted.
