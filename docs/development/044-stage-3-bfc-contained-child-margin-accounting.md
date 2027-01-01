# Stage 044 — BFC-contained child margin accounting

## Goal

Correct the Stage 043 regression where a block formatting context (BFC) root containing an in-flow block child was classified as an empty-through subtree. That classification reset its computed content height and discarded margins contained by the BFC boundary.

## Findings from exact-head CI

Actions run [50184500208](https://github.com/jilieryuyi/go-headless/actions/runs/50184500208) on commit `4526e03724af02f3b2f663cd0b9d2d7841c7df9f` failed on Ubuntu and Windows:

- The BFC parent fixture's computed following sibling position was 105px, while the assertion incorrectly expected 110px. The parent content origin is 10px, its content height is 80px, and the adjoining bottom margin strut is 15px.
- A wrapper containing a BFC descendant had zero content height because `emptyBlockSubtree` did not exclude a BFC root with an in-flow child. The correct wrapper and BFC content height is 40px: the empty child's 30px and 40px margins self-collapse to 40px inside the BFC.

## Implementation

- Update `emptyBlockSubtree` to reject a BFC root with an in-flow block child as an empty-through subtree.
- Keep a BFC root without in-flow children eligible for the existing empty-block path.
- Correct the following-sibling expected Y coordinate to 105px.
- Retain the 40px descendant fixture expectation, which verifies that the empty child's own margins self-collapse inside the BFC while remaining contained by the BFC root.

## Files

- `layout.go`
- `layout_test.go`
- `docs/development/043-stage-3-block-formatting-context-margin-boundaries.md`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

All layout regression tests remain together in `layout_test.go`.

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head GitHub Actions pass on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
