# Stage 1478 — Ignore display:none siblings at margin-collapse edges

## Goal

Ensure hidden siblings do not become false first/last in-flow children and therefore do not block top- or bottom-edge margin collection.

## Regression

Added `TestLayoutEmptyMarginStrutsIgnoreDisplayNoneSiblings` to the existing `layout_test.go`.

The outer block contains a hidden leading sibling, a visible empty block exposed through a `display:contents` wrapper, and a hidden trailing sibling. The hidden siblings have deliberately large authored margins (+500px top and +600px bottom) so accidental inclusion is visible.

Expected edge extrema:

- Top: `(+25, 0)` from the visible empty child.
- Bottom: `(+30, 0)` from the visible empty child.

The hidden siblings must neither interrupt edge discovery nor contribute their margins.

## Progress

- [x] Add leading and trailing `display:none` regression coverage.
- [x] Verify margins from hidden nodes are excluded.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused Stage 1477–1478 tests.
- [ ] Run signed-extrema regression and full suite: `go test ./... -count=1 -v -timeout 10s`.

No production code change. CI results are intentionally ignored; local validation is pending.
