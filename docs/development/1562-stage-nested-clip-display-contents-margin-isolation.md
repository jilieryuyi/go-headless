# Stage 1562 — nested overflow:clip interior margins through display:contents

Date: 2026-12-23  
Target branch: `main`

## Goal

Extend multi-child `overflow:clip` internal-margin isolation coverage to the flattened child sequence produced by nested `display:contents` wrappers.

## Regression coverage

Added `TestLayoutNestedOverflowClipInternalSiblingMarginsAcrossDisplayContents` to the existing root `layout_test.go`.

- Wraps each visible clip child in a `display:contents` element.
- Places `display:none` nodes carrying extreme positive/negative margins before, between, and after visible children.
- Keeps first/last visible child margins fixed and varies only the middle child's top/bottom margins from large positive to large negative values.
- Compares parent BFC, preceding sibling, ordinary ancestor, clip, and following sibling geometry across the variants.
- Adds no test file and makes no production-code change.

## Commit

- Regression: `ed5e0129b6c9dc43eb5f01baa617efa1d77abc0c`.

## Status

- [x] Regression authored and committed directly to `main`.
- [x] Regression grouped in the existing `layout_test.go`.
- [x] Development plan and roadmap updated.
- [ ] Focused test execution.
- [ ] Related layout test execution.
- [ ] Full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Local `go vet ./...`.
- [x] CI ignored by instruction.

**Validation is pending.** No passing local test or vet result is claimed.
