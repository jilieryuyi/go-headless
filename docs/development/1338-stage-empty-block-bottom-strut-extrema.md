# Stage 1338 — preserve nested empty-block bottom margin extrema without double-counting

## Reported failure

`TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut/mixed_signs` reported:

```
parent content height = 15, want 10 from nested collapsed margin strut
```

The fixture combines four margins in an empty two-level chain: +20px, -10px, -5px, and +15px. CSS margin collapse retains the largest positive and most-negative values, producing +20px + (-10px) = 10px.

## Root cause

`layoutBlock` already propagates bottom-edge margin extrema through `LayoutBox.bottomMarginStrut`. It also updates the public scalar `MarginBottom` when a child's bottom margin collapses through its parent.

The previous `emptyBlockMarginStrut` recursively re-read each descendant's scalar `MarginBottom`. That scalar may already represent a collapsed combination, so adding it alongside the descendant strut double-counted part of the bottom chain and lost the original negative extremum. In the reported mixed-sign case, this inflated the result to 15px.

## Fix

- Collect the top margins of the empty descendant chain separately using `emptyBlockTopMarginStrut`.
- Combine that top-edge strut once with the root box's already-propagated `bottomMarginStrut`.
- Do not recursively add descendant scalar bottom margins a second time.
- Keep BFC boundaries respected by the top-margin traversal.

The existing `TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut` continues to cover mixed-sign, all-positive, and all-negative cases. No new test file or test case was needed for the reported regression.

## Validation

- [x] Production fix committed to `main`.
- [x] Development plan updated.
- [ ] Run `go test ./... -run '^TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut$' -count=1 -v`.
- [ ] Run related Stage 1329–1338 margin-strut regressions, then `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
