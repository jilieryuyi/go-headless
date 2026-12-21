# Stage 1135 — Signed external margins between adjacent BFC roots

## Goal

Exercise CSS vertical sibling-margin collapse between adjacent BFC roots across negative, positive, and mixed-sign margins, while proving that descendant margins remain contained.

## Changes

- Added `TestLayoutAdjacentBFCSignedSiblingMarginsExcludeDescendantMargins` to the existing `layout_test.go`.
- Uses an `overflow: hidden` BFC followed by a `display: flow-root` BFC.
- Covers four external margin pairs:
  - negative / negative: -20px and -35px, expected collapsed gap -35px;
  - positive / negative: 30px and -12px, expected 18px;
  - negative / positive: -14px and 25px, expected 11px;
  - positive / positive: 22px and 35px, expected 35px.
- For every pair, compares the first BFC descendant top margin at 10px and 40px.
- Asserts the external gap is unchanged and equals the signed collapsed-margin result; the 30px descendant delta changes the first BFC height and following BFC position.
- No production layout code or additional test file was added.

## Validation

```sh
go test . -run '^TestLayoutAdjacentBFCSignedSiblingMarginsExcludeDescendantMargins$' -count=1 -timeout 10s
go test . -run 'TestLayout(AdjacentBFC|AdjacentSibling|BlockFormattingContext|FlowRoot|NestedBFC|NestedFlowRoot|NestedEmpty|EmptyBlock)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage checks signed external sibling-margin collapse across adjacent BFC roots while varying contained descendant margins. It does not implement complete float, inline, table, Flexbox, or Grid layout.
