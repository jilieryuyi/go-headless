# Stage 139 — CSS `:has()` mixed nested functional-selector lists

## Goal

Verify comma scoping and malformed-argument rejection when `:is()`, `:where()`, and `:not()` are mixed within a relative-selector compound.

## Plan

- [x] Add a valid mixed nesting case with multiple comma-separated alternatives at different functional levels.
- [x] Assert nested commas remain scoped while a top-level comma separates two relative-selector branches.
- [x] Assert the valid selector parses as one relative selector and survives serialization round-trip.
- [x] Cover empty, trailing-comma, leading-comma, and truncated `:not()` arguments.
- [x] Add representative valid and malformed forms to the relative-selector Fuzz seed corpus.
- [ ] Verify exact-head regular CI across Ubuntu, macOS, and Windows.
- [ ] Verify exact-head bounded relative-selector Fuzz workflow.

## Implementation

Added `TestCSSHasMixedFunctionalSelectorNestingAndNotBoundaries` and extended the seed corpus in root `css_test.go`. The regression checks a mixed `:is(:where(...), :not(...))` expression, top-level versus nested comma scoping, and malformed `:not()` argument boundaries. It also verifies forgiving `:is()` behavior: an invalid nested alternative is discarded when a valid alternative remains, while an `:is()` list with no valid alternatives is rejected.

The first CI run exposed an incorrect test expectation rather than a parser defect: the test treated an invalid nested `:not()` branch as fatal even though the enclosing `:is()` list is forgiving. The regression was corrected to reflect that behavior, and an explicit positive case was added. No production parser code was changed.

## Verification

- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50242849989](https://github.com/jilieryuyi/go-headless/actions/runs/50242849989)).
- [x] Verify bounded relative-selector Fuzz (run [50242850041](https://github.com/jilieryuyi/go-headless/actions/runs/50242850041)).
- Initial failing CI run: [50242632533](https://github.com/jilieryuyi/go-headless/actions/runs/50242632533) (identified the invalid test assumption).
- Corrected source commits: `09145c8a0882e81637849710bcf4f65457b43742` and `969d7e3d4ed7fab2a53f47b5268863a991fc4a20`.

## Follow-up

Continue adding CSS parser regression cases to root `css_test.go`; avoid splitting tests for the same module into separate files.
