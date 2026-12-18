# Stage 152 — CSS pseudo-class grammar and name-boundary audit

## Goal

Audit supported pseudo-class names and functional pseudo-class grammar at case, delimiter, and unsupported-selector boundaries. Verify pseudo-class name case normalization, argument requirements, nested delimiters, and consistent rejection of unsupported pseudo-classes/pseudo-elements.

## Planned work

- [x] Verify supported pseudo-class names are ASCII case-insensitive while their argument parsing remains correct.
- [x] Verify functional pseudo-classes require balanced delimiters and reject empty or trailing-garbage arguments according to each function's strict/forgiving rules.
- [x] Verify unsupported pseudo-classes and pseudo-elements are rejected consistently in top-level selectors and nested functional selector lists.
- [x] Verify simple pseudo-classes reject unexpected function arguments and functional pseudo-classes reject missing parentheses.
- [x] Cover mixed-case An+B keywords and coefficients where supported.
- [x] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [x] Change production code only for reproducible parser/matcher defects.
- [x] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve the current supported pseudo-class subset and documented forgiving/unforgiving selector-list behavior.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.


## Validation and test-fixture correction

The first CI run found only incorrect test expectations, not production defects:

- `p:LAST-CHILD` was expected to match the last `p`, but a later `div` sibling made that expectation invalid; the test now checks `:LAST-OF-TYPE`.
- `:IS(.FEATURED)` and `:WHERE(.FEATURED)` incorrectly assumed class values are case-insensitive. Pseudo-class names are ASCII case-insensitive, but selector arguments retain normal class-value case sensitivity; fixtures now use `.featured`.

No production code change was required in Stage 152. All tests remain colocated in root `css_test.go`.

## Stage 152 closure

<badge color="success">COMPLETE</badge>

Coverage includes mixed-case simple and functional pseudo-class names, uppercase An+B `N` and `ODD`, strict/forgiving functional selector argument behavior, empty/missing/unbalanced/trailing arguments, unsupported pseudo-classes, and unsupported pseudo-elements.

Final exact-head validation for test commit `8a7aff220764052d85573a37bfeb50b1aea3b5dd`:

- `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu, macOS, and Windows: [Go CI 50251293247](https://github.com/jilieryuyi/go-headless/actions/runs/50251293247).
- Bounded CSS relative-selector Fuzz passed: 631,867 executions in 30 seconds, no failures: [Fuzz 50251293191](https://github.com/jilieryuyi/go-headless/actions/runs/50251293191).

Stage 152 is closed. Proceed to Stage 153 in the CSS selector audit sequence.
