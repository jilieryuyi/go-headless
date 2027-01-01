# Stage 1561 — nested overflow:clip interior sibling margin isolation

Date: 2026-12-23  
Target branch: `main`

## Goal

Protect the outer flow geometry around a multi-child `overflow:clip` from margins that belong only to an interior sibling pair.

## Regression coverage

Added `TestLayoutNestedOverflowClipInternalSiblingMarginsDoNotMoveOuterFlow` to the existing root `layout_test.go`.

- Builds a fixed-height parent BFC containing a preceding sibling, a fixed-height ordinary ancestor, a multi-child `overflow:clip`, and a following sibling.
- Keeps the first and last visible child margins constant while changing only the middle child's top/bottom margins between large positive and large negative values.
- Compares the parent BFC, both adjacent siblings, the ordinary ancestor, and the clip box across all three variants.
- Includes a `display:none` sibling with extreme margins to ensure hidden nodes do not contaminate the flattened layout-child association.
- Adds no new test file and makes no production-code change.

## Commits

- Initial grouped regression: `6d66dde2473cd28010ca37d78775f5288cb4b688`.
- Corrected Go multi-return fixture binding: `956407c7cf7e8eab2d8713e918ee4137843b4d51`.

## Status

- [x] Regression authored and committed directly to `main`.
- [x] Test kept in the existing `layout_test.go`.
- [ ] Focused test execution.
- [ ] Related layout test execution.
- [ ] Full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Local `go vet ./...`.
- [x] CI ignored by instruction.

**Validation is pending.** No passing test or vet result is claimed. The test source was reviewed for Go multi-value return assignment and corrected, but it has not been executed in this environment.
