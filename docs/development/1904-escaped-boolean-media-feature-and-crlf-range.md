# Stage 1904 — Decode escaped boolean media feature names without consuming range syntax

**Status: implementation committed; local verification pending.**

## Reported regressions

The user reported two failures:

- `screen and (\\77 idth)` did not match at an 800×600 viewport.
- `(900px > width > 40p\\78\\r\\n)` was rejected by the range validation test.

## Root causes and changes

1. Whole-body identifier decoding was gated on the raw body containing no whitespace. That incorrectly rejected a valid hexadecimal escape terminator between `\\77` and `idth`. Both feature validation and matching now attempt a complete identifier decode and accept it only if the **decoded result** contains no media-query grammar separators. Thus `\\77 idth` becomes `width`, while a decoded range expression containing spaces/operators is not consumed as one identifier.
2. The CRLF regression fixture used literal CSS escapes `\\r\\n` after `\\78`, not an actual CRLF terminator. The Go string now contains `\\78\r\n`, so the CSS escape consumes the actual CRLF whitespace terminator, as intended.

## Progress

- [x] Apply the decoded-result guard in both `cssViewportFeatureCanEvaluate` and `cssViewportFeatureMatches`.
- [x] Preserve range-expression tokenization by rejecting whole-body decode when decoded grammar separators remain.
- [x] Correct the CRLF test fixture in the existing `page_pipeline_test.go`.
- [x] Keep all tests in the existing media-query test file.
- [ ] User runs focused and full Go tests; update completion state from actual output.

## Verification

```powershell
git pull origin main
go test . -run 'TestCSSViewportRangeChainOperatorValidation|TestCSSViewportMediaTypeWithNestedConditions' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI results are ignored per project instructions. No test pass is claimed until the user reports local results.
