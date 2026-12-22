# Stage 1469 — Preserve nested BFC empty-block bottom-edge extrema

## Goal

Keep the original positive and negative bottom-margin extrema available when collecting the bottom edge of nested empty blocks contained by a block formatting context.

## Findings

The three reported cases all lost an extremum at an intermediate nested box. `layoutBlock` already accumulated the original margin extrema in `LayoutBox.bottomMarginStrut`. However, `emptyBlockBottomMarginStrut` initialized from `LayoutBox.MarginBottom`, which is a mutable used-value field and may have been rewritten after parent/child margin collapse.

## Implementation

- Initialize bottom-edge collection from `box.bottomMarginStrut`.
- Retain recursive descendant collection and the existing BFC boundary check.
- Keep regression coverage in the existing `layout_test.go`; no additional test file.

## Progress

- [x] Root cause identified from the three signed-extrema mismatches.
- [x] Implementation committed directly to `main`.
- [x] Roadmap and bugfix tracker updated.
- [ ] Run focused test: `go test ./... -run '^TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut$' -count=1 -v`.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

## Commits

- Code: `30a2be0739de982b7abf24462d8f36fc700eae9f`
- Roadmap: `4a50c66f20f4615c4571fcc9fbc4c7b4e65ad979`
- Bugfix tracker: `824ded218a83e22e027ba18a72950920c2ffbe26`

CI results are intentionally ignored. Local test results remain pending until supplied by the user or run in an environment with the repository checkout.
