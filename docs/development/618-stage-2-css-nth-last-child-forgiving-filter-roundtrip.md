# Stage 618 — :nth-last-child() nested forgiving-filter round-trip

**Status: IMPLEMENTED; VALIDATION PENDING**

## Objective
Verify nested forgiving selector-list recovery remains stable when used inside the `of S` filter of `:nth-last-child()`, including sibling counting from the end.

## Changes
- Added `TestCSSNthLastChildNestedForgivingFilterRoundTrip` in root `css_test.go`.
- Uses an invalid UTF-8 branch inside nested `:is()` and a valid sibling-filter branch.
- Verifies `:nth-last-child(1 of S)` selects only the last sibling matching the surviving filter.
- Serializes and reparses the selector, then reasserts reverse sibling matching.
- Asserts specificity and computed-style cascade remain unchanged.
- No production change was needed; the increment adds regression coverage.

## Files
- `css_test.go` — CSS tests remain colocated in the root module.

## Validation
- Test commit: `e4a7dc192d0c0f60e353ece811212bb398505c6d`.
- Exact-head Go run [50456561650](https://github.com/jilieryuyi/go-headless/actions/runs/50456561650) queued; CSS Fuzz [50456561663](https://github.com/jilieryuyi/go-headless/actions/runs/50456561663) in progress at inspection.
- Local Go execution is not claimed.
- CI failure or queue delay does not block Stage 620.

## Handoff
Continue with nested forgiving-filter semantics for a second reverse-sibling formula while exact-head CI runs.
