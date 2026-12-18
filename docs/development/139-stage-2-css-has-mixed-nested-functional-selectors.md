# Stage 139 — CSS `:has()` mixed nested functional-selector lists

## Goal

Verify comma scoping and malformed-argument rejection when `:is()`, `:where()`, and `:not()` are mixed within a relative-selector compound.

## Plan

- [x] Add a valid mixed nesting case with multiple comma-separated alternatives at different functional levels.
- [x] Assert the valid selector parses as one relative selector and survives serialization round-trip.
- [x] Cover empty, trailing-comma, leading-comma, and truncated `:not()` arguments.
- [x] Add representative valid and malformed forms to the relative-selector Fuzz seed corpus.
- [ ] Verify exact-head regular CI across Ubuntu, macOS, and Windows.
- [ ] Verify exact-head bounded relative-selector Fuzz workflow.

## Implementation

Added `TestCSSHasMixedFunctionalSelectorNestingAndNotBoundaries` and extended the seed corpus in root `css_test.go`. The regression checks a mixed `:is(:where(...), :not(...))` expression and malformed `:not()` argument boundaries.

No production parser code was changed; this stage records expected parser behavior with focused regressions.

## Verification

The source test commit is on `main`. Exact-head regular CI and bounded Fuzz results are pending.

## Follow-up

Continue adding CSS parser regression cases to root `css_test.go`; avoid splitting tests for the same module into separate files.
