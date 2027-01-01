# Stage 149 — CSS structural pseudo-class and An+B boundary audit

## Goal

Audit supported structural pseudo-classes and the `An+B` formula parser/matcher at edge boundaries. Focus on sibling indexing, reverse indexing, type filtering, `of <selector-list>` filtering, and malformed formulas. Preserve the existing selector subset and avoid broadening into unsupported browser behavior.

## Planned work

- [x] Review structural pseudo-class behavior for elements, document roots, text nodes, comments, and detached nodes.
- [x] Add table-driven tests for `:first-child`, `:last-child`, `:only-child`, `*-of-type`, and `:empty` boundaries.
- [x] Audit `An+B` formula normalization and matching for positive, zero, and negative coefficients/offsets, odd/even, integer-only formulas, and arithmetic boundaries.
- [x] Audit `:nth-child(... of ...)` and `:nth-last-child(... of ...)` selector-list filtering, nested structural filters, and reverse index calculations.
- [x] Verify malformed/unbalanced `of` clauses, nested parentheses/brackets/quotes, escaped tokens, and invalid `of` usage on `*-of-type` selectors are rejected consistently.
- [x] Add regression cases and any Fuzz seeds to root `css_test.go`; do not create a separate CSS test file.
- [x] Change production code only for reproducible incorrect matching or parser acceptance/rejection.
- [x] Run focused tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz before closure.

## Implementation constraints

- Keep all CSS selector tests in root `css_test.go`.
- Keep parser behavior aligned with existing forgiving/strict selector-list rules.
- Do not change public APIs or add unsupported pseudo-classes.
- Record each discovered defect, correction, commit, and validation result here and in the top-level development plan/roadmap.

## Initial source review

Existing coverage includes common structural selectors, `:empty`, basic `An+B` expressions, whitespace normalization, `of` filtering, nested functional filters, and specificity. Stage 149 will concentrate on less-covered formula sign/zero boundaries, malformed nested `of` delimiters, and tree-shape edge cases before modifying production code.


## Initial implementation

Added two table-driven regressions to root `css_test.go`:

- `TestCSSNthChildAnBCoefficientAndOffsetBoundaries` covers zero, positive, and negative coefficients; signed offsets; and formula sequences that start at or below the first sibling.
- `TestCSSNthLastChildAnBCoefficientAndOffsetBoundaries` covers the same formula families while checking reverse sibling indexing.

The cases include `0n+3`, `-n+3`, `+2n+1`, `2n-1`, `-2n+5`, `n-2`, and `3n-1`. No production change has been made; the current matcher is being checked against explicit expected sibling sets.

Test commits: `d7e0d529f0d1c8546865d448920ee2568cc317f5` and `de6da468f6ad7e4a519cae74d1851ba3886d90f5`.

Exact-head verification pending: [cross-platform Go CI 50247221447](https://github.com/jilieryuyi/go-headless/actions/runs/50247221447) and [bounded Fuzz 50247221433](https://github.com/jilieryuyi/go-headless/actions/runs/50247221433).


## Initial CI feedback and fixture correction

The first CI attempt [50247221447](https://github.com/jilieryuyi/go-headless/actions/runs/50247221447) checked commit `d7e0d529` and found an incorrect expected set for `n-2`: the formula also matches sibling index 1 (choose n=3), so the expected set must include all tested positive indices. Corrected the forward and reverse expectations in test commit `de6da468f6ad7e4a519cae74d1851ba3886d90f5`. This was a test expectation error, not a production defect. Exact-head reruns for the corrected commit: [Go CI 50247241147](https://github.com/jilieryuyi/go-headless/actions/runs/50247241147), [Fuzz 50247241109](https://github.com/jilieryuyi/go-headless/actions/runs/50247241109).


## Reverse-index fixture correction

The corrected-head run [50247241147](https://github.com/jilieryuyi/go-headless/actions/runs/50247241147) exposed two remaining expected-set mistakes in the reverse-index cases: `-n+2` selects the final two siblings, and `n-2` eventually generates every positive index. Updated only the table expectations in commit `388c19b9ddaae41ed11f81925587787c0a443a16`; no production behavior has been changed. Exact-head reruns are queued: [Go CI 50247404760](https://github.com/jilieryuyi/go-headless/actions/runs/50247404760), [Fuzz 50247404764](https://github.com/jilieryuyi/go-headless/actions/runs/50247404764).


## Structural sibling-boundary coverage

Added `TestCSSStructuralPseudoClassesIgnoreNonElementSiblings` to root `css_test.go`. It verifies that comments and text nodes do not affect element sibling positions for `:first-child`, `:last-child`, `:only-child`, and the corresponding `*-of-type` selectors. The existing `:empty` comment/text behavior remains covered by `TestCSSEmptyPseudoClassIgnoresCommentsButNotText`.

Test commits: `c3bd4cd90aa804364e49d99d5dad0873fefdd2a8`, `ee81692594f41bc86b3a747c9c4d2b707ba3b25c`.

The corrected An+B suite passed cross-platform test/vet on Ubuntu, macOS, and Windows: [run 50247404760](https://github.com/jilieryuyi/go-headless/actions/runs/50247404760). Fuzz for that commit remains in progress [run 50247404764](https://github.com/jilieryuyi/go-headless/actions/runs/50247404764). The newer structural-test head is undergoing exact-head validation: [Go run 50247521029](https://github.com/jilieryuyi/go-headless/actions/runs/50247521029), [Fuzz run 50247521183](https://github.com/jilieryuyi/go-headless/actions/runs/50247521183).


## Latest exact-head validation

- [x] The latest structural and An+B regression suite passes tests and vet on Ubuntu, Windows, and macOS: [run 50247521029](https://github.com/jilieryuyi/go-headless/actions/runs/50247521029).
- [ ] Bounded CSS relative-selector Fuzz for the same exact head is still running: [run 50247521183](https://github.com/jilieryuyi/go-headless/actions/runs/50247521183).
- No production code changes were necessary in this implementation slice; the changes so far are colocated regression tests and corrected expected sibling sets.


## An+B and nested `of` implementation update

Expanded the root `css_test.go` suite with:

- `TestCSSNthFormulaExplicitSignsAndZeroOffset`: explicit plus/minus signs, `+n`, `-n`, zero offsets, and zero coefficients.
- `TestCSSNthOfClauseMalformedNestingBoundaries`: unbalanced functional/attribute delimiters, empty/trailing selector-list members, and malformed nested filters.
- `TestCSSNthOfClauseKeywordInsideQuotedAttribute`: confirms the token `of` inside a quoted attribute value is not mistaken for the top-level `of` delimiter.
- `TestCSSNthOfClauseNestedSelectorListForwardAndReverse`: checks nested `:is()` and `:not()` filters in forward and reverse sibling indexing.

Test commits: `01454dcc7a1a839143aea09ffbed65c0aa10da1d` and `a70a28c4696db608bad613ff8812fe7cd51a37d8`. No production code changed in this slice.

Earlier structural/An+B suite exact-head verification passed cross-platform tests/vet [run 50247521029](https://github.com/jilieryuyi/go-headless/actions/runs/50247521029) and bounded Fuzz [run 50247521183](https://github.com/jilieryuyi/go-headless/actions/runs/50247521183). Validation for the expanded test suite is pending: [Go run 50247832617](https://github.com/jilieryuyi/go-headless/actions/runs/50247832617), [Fuzz run 50247832664](https://github.com/jilieryuyi/go-headless/actions/runs/50247832664). These runs were created for the first test commit; the final exact-head run will be recorded after the last colocated test adjustment.


## CI semantics correction

The expanded suite initially failed on `li:nth-child(2n of .active, :is(.featured,))`. CI confirmed this is not malformed: `:is()` uses a forgiving selector list, so its empty member is discarded while the valid `.featured` member remains. Removed this case from the malformed-input expectations and added `TestCSSNthOfClauseForgivingNestedIsList` to assert the forgiving behavior explicitly. Strict outer `of` selector-list failures and malformed delimiters remain covered. This was a test classification correction; no production code changed.

Failing test run: [50247851786](https://github.com/jilieryuyi/go-headless/actions/runs/50247851786). Correction commit: `056f59138345264bd39e0573be752e96f92cceb9`. Exact-head CI/Fuzz are pending.


Added one more strict-list boundary: `li:nth-child(2n of .active, :not(.featured,))` must be rejected because `:not()` uses an unforgiving selector list, contrasting with the accepted forgiving nested `:is()` case. Test commit: `960946540d785ceb8df4d3dd98193c6b334b1883`. Exact-head CI and Fuzz are queued: [Go 50248020423](https://github.com/jilieryuyi/go-headless/actions/runs/50248020423), [Fuzz 50248020367](https://github.com/jilieryuyi/go-headless/actions/runs/50248020367).


## Detached-node and integer-overflow audit

Added root-level `css_test.go` coverage for detached elements, document-root structural behavior, and the minimum signed integer An+B offset. CI for test commit `c5a2db864329539c81eaabd45f69484e05eec17b` exposed two findings:

1. The document element is an element child of the document node, so it correctly matches `:first-child` and `:nth-child(1)`. The initial negative expectation was a test mistake and has been corrected.
2. `index - b` used native `int` arithmetic. For a valid minimum-integer offset, subtraction overflowed and rejected a mathematically valid An+B match. This was a reproducible production defect.

Production fix: use `math/big` for the An+B delta, divisibility, and non-negative quotient check, avoiding overflow for all parsed integer coefficients/offsets. Production commit `c2272448d818dcd55917b975bae8f786e852da28`; corrected tests commit `fdf71ccace913b9672a6b49b080d5677e735643e`.

The reproducing CI run is [50248202441](https://github.com/jilieryuyi/go-headless/actions/runs/50248202441). Exact-head validation after the fix is pending: [Go 50248293872](https://github.com/jilieryuyi/go-headless/actions/runs/50248293872), [Fuzz 50248293830](https://github.com/jilieryuyi/go-headless/actions/runs/50248293830).


## Overflow-safe hot-path refinement

Refined the An+B overflow fix after review: ordinary in-range sibling arithmetic remains on the original native-int fast path. Only subtraction overflow or the `MinInt / -1` quotient edge uses `math/big`. This preserves normal selector matching performance while keeping extreme valid formulas correct. Production commit: `b9a5bbdc340ad4bfd07abbda65b4223a1661a497`.

The prior exact-head test commit `fdf71ccace913b9672a6b49b080d5677e735643e` passed Ubuntu and macOS test/vet; Windows was still completing at the time of this note. Its bounded Fuzz run was also pending. Final optimized-head validation will be recorded separately.


## Extreme-offset negative case clarification

A second An+B case with a negative coefficient and a very negative offset was initially assigned the wrong expected result. Its equation has no non-negative integer solution for positive sibling indices, so the correct result is no match. Updated the table-driven test to assert both the positive overflow case (`n + MinInt`) and this negative case. No production change was required for this expectation correction. Test commit: `d7e0ee7db748d3657994e73e569980481b2b2d26`.

Exact-head validation for this final test update: [Go 50248510394](https://github.com/jilieryuyi/go-headless/actions/runs/50248510394), [Fuzz 50248510408](https://github.com/jilieryuyi/go-headless/actions/runs/50248510408). Ubuntu has passed; macOS, Windows, and Fuzz are still running.


## Stage 149 closure

<badge color="success">COMPLETE</badge>

All planned structural pseudo-class, An+B, nested `of` filtering, malformed-input, and tree-boundary audits are complete. All regression tests remain colocated in root `css_test.go`.

The minimum signed An+B offset exposed a real subtraction-overflow defect. The matcher now preserves its native-int fast path and uses `math/big` only when subtraction overflow is detected. The fix and refinement are in production commits `c2272448d818dcd55917b975bae8f786e852da28` and `b9a5bbdc340ad4bfd07abbda65b4223a1661a497`. Tests cover both a mathematically valid extreme-offset match and a negative-coefficient case with no positive sibling solution.

Final exact-head validation for test commit `d7e0ee7db748d3657994e73e569980481b2b2d26` (including the production fix) passed:

- Cross-platform `CGO_ENABLED=0 go test ./...` and `go vet ./...` on Ubuntu, macOS, and Windows: [Go CI 50248510394](https://github.com/jilieryuyi/go-headless/actions/runs/50248510394).
- Bounded CSS relative-selector Fuzz: 100,361 executions in 31 seconds, no failures: [Fuzz 50248510408](https://github.com/jilieryuyi/go-headless/actions/runs/50248510408).

Stage 149 is closed. Next work should proceed to Stage 150 in the Stage 2 CSS selector audit sequence.
