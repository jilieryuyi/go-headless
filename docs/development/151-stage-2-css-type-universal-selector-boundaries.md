# Stage 151 — CSS type and universal selector matching boundaries

## Goal

Audit type selectors and the universal selector across parsing, matching, specificity, and HTML element-name case behavior. Focus on standalone and compound universal selectors, universal selectors in combinator chains, ASCII case-insensitive HTML type matching, non-ASCII identifier exactness, and escaped type-name tokens.

## Planned work

- [x] Verify standalone `*`, compound `*.class` / `*#id`, and universal selectors on both sides of combinators.
- [x] Verify HTML type names are ASCII case-insensitive without applying Unicode-wide case folding to non-ASCII names.
- [x] Verify escaped type-name identifiers and delimiter-like escaped characters remain consistent between parsing and matching.
- [x] Verify type, ID, and class matching case rules remain distinct.
- [x] Verify invalid universal/type combinations and malformed type identifiers are rejected consistently.
- [x] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [x] Change production code only for reproducible matching/parser defects.
- [x] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve the existing supported selector subset and CSS specificity rules.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.


## Initial regression findings and production fixes

Added root `css_test.go` coverage for standalone `*`, universal selectors in descendant/child/adjacent-sibling chains, ASCII type-name case handling, and case-sensitive IDs/classes.

The first exact-head test run confirmed two matcher defects: standalone `*` was parsed but treated as a literal tag name, and `strings.EqualFold` applied Unicode-wide case folding to type names. Production commits `49eabfb6562694cd3ada2a86d9fe6daf8bedb9db` and `d05a72effed9eeecab80fef1dcacf61964b2083d` added explicit universal matching and an ASCII-only type-name comparator, including `:first-of-type` / `:nth-of-type` sibling classification.

The HTML parser normalizes tag names, so the non-ASCII Kelvin-sign matching regression was revised to construct DOM nodes directly. This isolates CSS matcher semantics from tokenizer normalization; this was a test-fixture correction, not a production defect.

Final test commit: `80645b8546f30ae74902b7f96624cf7570e426ff`. Cross-platform `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu, macOS, and Windows: [Go CI 50250830938](https://github.com/jilieryuyi/go-headless/actions/runs/50250830938). Exact-head bounded Fuzz is still running: [50250830820](https://github.com/jilieryuyi/go-headless/actions/runs/50250830820).


## Stage 151 closure

<badge color="success">COMPLETE</badge>

The universal selector now matches any element when used standalone; universal selectors in compounds and combinator chains retain their existing behavior. Type selector matching uses ASCII-only case folding, avoiding Unicode-wide equivalence between distinct identifiers. The same comparison rule is used by `:first-of-type`, `:last-of-type`, `:only-of-type`, and `:nth-of-type` matching. ID and class values remain case-sensitive.

All tests remain in root `css_test.go`. Existing escaped type-name coverage and invalid universal/type compound tests were retained; new cases cover standalone `*`, universal selectors in combinator chains, ASCII type-name variants, and non-ASCII exactness using directly constructed DOM nodes to avoid HTML-tokenizer name normalization.

Production fixes:
- `49eabfb6562694cd3ada2a86d9fe6daf8bedb9db`: standalone universal matching and ASCII-only type comparator.
- `d05a72effed9eeecab80fef1dcacf61964b2083d`: apply ASCII-only type comparison to structural and nth-of-type sibling indexing.

Final exact-head validation for test commit `80645b8546f30ae74902b7f96624cf7570e426ff`:

- `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu, macOS, and Windows: [Go CI 50250830938](https://github.com/jilieryuyi/go-headless/actions/runs/50250830938).
- Bounded CSS relative-selector Fuzz passed: 572,553 executions in 31 seconds, no failures: [Fuzz 50250830820](https://github.com/jilieryuyi/go-headless/actions/runs/50250830820).

Stage 151 is closed. Proceed to Stage 152 in the CSS selector audit sequence.
