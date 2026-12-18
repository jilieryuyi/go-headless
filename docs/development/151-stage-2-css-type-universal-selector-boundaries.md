# Stage 151 — CSS type and universal selector matching boundaries

## Goal

Audit type selectors and the universal selector across parsing, matching, specificity, and HTML element-name case behavior. Focus on standalone and compound universal selectors, universal selectors in combinator chains, ASCII case-insensitive HTML type matching, non-ASCII identifier exactness, and escaped type-name tokens.

## Planned work

- [ ] Verify standalone `*`, compound `*.class` / `*#id`, and universal selectors on both sides of combinators.
- [ ] Verify HTML type names are ASCII case-insensitive without applying Unicode-wide case folding to non-ASCII names.
- [ ] Verify escaped type-name identifiers and delimiter-like escaped characters remain consistent between parsing and matching.
- [ ] Verify type, ID, and class matching case rules remain distinct.
- [ ] Verify invalid universal/type combinations and malformed type identifiers are rejected consistently.
- [ ] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [ ] Change production code only for reproducible matching/parser defects.
- [ ] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve the existing supported selector subset and CSS specificity rules.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.


## Initial regression findings and production fixes

Added root `css_test.go` coverage for standalone `*`, universal selectors in descendant/child/adjacent-sibling chains, ASCII type-name case handling, and case-sensitive IDs/classes.

The first exact-head test run confirmed two matcher defects: standalone `*` was parsed but treated as a literal tag name, and `strings.EqualFold` applied Unicode-wide case folding to type names. Production commits `49eabfb6562694cd3ada2a86d9fe6daf8bedb9db` and `d05a72effed9eeecab80fef1dcacf61964b2083d` added explicit universal matching and an ASCII-only type-name comparator, including `:first-of-type` / `:nth-of-type` sibling classification.

The HTML parser normalizes tag names, so the non-ASCII Kelvin-sign matching regression was revised to construct DOM nodes directly. This isolates CSS matcher semantics from tokenizer normalization; this was a test-fixture correction, not a production defect.

Final test commit: `80645b8546f30ae74902b7f96624cf7570e426ff`. Cross-platform `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu, macOS, and Windows: [Go CI 50250830938](https://github.com/jilieryuyi/go-headless/actions/runs/50250830938). Exact-head bounded Fuzz is still running: [50250830820](https://github.com/jilieryuyi/go-headless/actions/runs/50250830820).
