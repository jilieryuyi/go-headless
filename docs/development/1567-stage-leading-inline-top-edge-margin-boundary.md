# Stage 1567 — leading inline content stops top-edge margin collapse through display:contents

Date: 2026-12-23  
Branch: `main`

## Goal

Cover the leading-edge counterpart to the existing trailing-inline-content regressions. A non-whitespace text node or inline-level element encountered before the first in-flow block child must stop that child's top margin from escaping through nested `display:contents` wrappers. Whitespace-only and `display:none` nodes remain transparent.

## Regression

Added `TestLayoutEmptyTopMarginStrutStopsAtLeadingInlineContentThroughDisplayContents` to the existing root `layout_test.go`.

Cases:
- Leading text: outer authored top margin (+12) only.
- Leading inline element: outer authored top margin (+12) only.
- Leading whitespace: child top margin collapses through (+90).
- Leading `display:none` element: child top margin collapses through (+90).

Each case lays out the nested `display:contents` tree, checks the outer box maps to its source DOM node, and asserts the collected top-edge positive/negative extrema.

No production code changed and no new test file was created.

## Commit

- Regression: `f2d229fa3f796f8db54c37bc139fbe55c767b0ed`.

## Status

- [x] Regression implementation committed directly to `main`.
- [x] Reused existing `layout_test.go`.
- [ ] Run focused and adjacent layout tests.
- [ ] Run full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Run local `go vet ./...`.
- [x] Ignore all CI results.

**Local validation pending.** No test/vet success is claimed.
