# Stage 150 — CSS selector combinator and tokenization boundary audit

## Goal

Audit ordinary CSS selector combinators and top-level selector tokenization at syntax and matching boundaries. Focus on descendant, child, adjacent-sibling, and general-sibling combinators; escaped punctuation that resembles combinator tokens; whitespace; non-element siblings; and malformed combinator sequences.

## Planned work

- [ ] Review `tokenizeCSSSelector`, `parseSelectorList`, `cssSelector.matches`, and sibling traversal helpers.
- [ ] Add table-driven coverage for whitespace around combinators and mixed combinator chains.
- [ ] Verify escaped `>`, `+`, `~`, and escaped whitespace remain part of identifiers rather than becoming combinator tokens.
- [ ] Verify adjacent/general sibling matching skips text and comment nodes and remains within the same parent.
- [ ] Verify malformed, repeated, leading, and trailing combinators are rejected without losing valid selector-list branches.
- [ ] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [ ] Modify production code only for reproducible tokenizer/parser/matcher defects.
- [ ] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve the existing supported selector subset and forgiving selector-list recovery rules.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.
