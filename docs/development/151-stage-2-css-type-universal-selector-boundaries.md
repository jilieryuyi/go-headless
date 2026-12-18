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
