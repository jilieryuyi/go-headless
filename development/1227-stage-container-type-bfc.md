# Stage 1227 — Container-type BFC margin boundaries

## Scope

Recognize CSS query containers that imply layout containment as independent formatting-context roots for the existing block-flow margin-collapse implementation.

## Changes

- Added the initial computed value `container-type: normal`.
- Validated the currently modeled keywords: `normal`, `size`, `inline-size`, and `scroll-state`.
- Treat `container-type: size` and `container-type: inline-size` as BFC roots because they imply layout containment.
- Keep `normal`, `scroll-state`, and invalid values as non-BFC controls.
- Add geometry-based cases to the existing `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` table in `layout_test.go`. No new test file.

## Validation

- Source and grouped regression changes committed directly to `main`.
- Focused test, full Go test suite, and vet have not been run in this environment. Run locally and report results; CI is intentionally ignored.

## Boundaries

This implements only computed-value recognition and margin-containment classification. It does not implement container query evaluation, query units, style-query matching, or full layout containment behavior.
