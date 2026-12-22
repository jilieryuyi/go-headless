# Stage 1305 — computed inline flow-root box recognition

## Problem

The previous Stage 1304 fix admitted only the literal `inline-block` value. CSS Display also represents inline-block as the two-keyword form `inline flow-root`; the block traversal's inline-level gate must admit that equivalent atomic formatting context as well.

## Change

- Extend `isAtomicInlineBlockDisplay` to accept `inline-block`, `inline flow-root`, and `flow-root inline`.
- Reuse the existing traversal checks and BFC classifier.
- Reuse the Stage 1302 regression in `layout_test.go`; no new test file.

## Validation

- [ ] Run `go test ./... -run '^TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight$' -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [ ] Run `go vet ./...`.
- CI results intentionally ignored.
