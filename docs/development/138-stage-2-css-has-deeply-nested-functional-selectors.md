# Stage 138 — CSS `:has()` deeply nested functional-selector boundaries

## Goal

Exercise deeply nested functional pseudo-classes inside a relative-selector compound. Verify balanced input is accepted, serialization remains parseable, and truncated nesting is rejected.

## Plan

- [x] Generate 64 alternating `:is()` and `:where()` function levels.
- [x] Assert balanced nesting parses as one relative selector with its implicit anchor and one compound.
- [x] Assert serialized output can be parsed again.
- [x] Remove the final closing parenthesis and assert rejection.
- [ ] Verify exact-head regular CI across Ubuntu, macOS, and Windows.
- [ ] Verify exact-head bounded relative-selector Fuzz workflow.

## Implementation

Added `TestCSSHasDeeplyNestedFunctionalSelectorBoundaries` to root `css_test.go`. It constructs 64 nested functional pseudo-classes, checks successful parsing and round-trip behavior, then verifies that truncating the final closer is rejected.

No production code was changed. The test targets parser boundaries only and makes no claim about a supported maximum nesting depth.

## Verification

The source test is committed on `main`. Exact-head CI and bounded fuzz results are pending.

## Follow-up

Keep CSS selector parser regressions colocated in root `css_test.go`. Only change production parsing behavior when a failing regression or fuzz case demonstrates a concrete defect.
