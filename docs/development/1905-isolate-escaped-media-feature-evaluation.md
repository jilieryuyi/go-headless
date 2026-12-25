# Stage 1905 — Isolate remaining escaped media-feature evaluation failures

**Status: diagnostic regression assertions committed; awaiting local test output.**

## Current report

The user reran the suite after Stage 1904 and reported the same two failures:

- `cssViewportFeatureCanEvaluate("(900px > width > 40p\\78\\r\\n)")` returns false.
- `stylesheetMediaAppliesForViewport("screen and (\\77 idth)", 800, 600)` returns false.

Stage 1904's source changes are present on `main`, but the reported result proves they were not sufficient. No passing result is claimed.

## New stage isolation

The existing `page_pipeline_test.go` now asserts the outer lexical stages for the escaped boolean query independently:

1. `cssMediaOperatorBoundariesValid`
2. `splitCSSMediaList`
3. `splitCSSMediaAnd`
4. `cssViewportFeatureCanEvaluate`
5. `cssViewportFeatureMatches`

The range-chain table now separately checks:

- decoding the escaped dimension unit `p\\78` to `px`;
- parsing `40p\\78` as a 40px range length;
- tokenizing the five range operands and retaining `width` in the feature position.

These checks are deliberately placed in the existing test file. They will identify whether the remaining failure is in escape decoding, media operator/list splitting, range tokenization, or the final stylesheet evaluator before another production-code change is made.

## Verification

```powershell
git pull origin main
go test . -run 'TestCSSViewportRangeChainOperatorValidation|TestCSSViewportMediaTypeWithNestedConditions' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI is ignored per project instructions. Fix the exact failing stage after the user supplies the focused output.
