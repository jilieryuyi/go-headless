# Stage 149 — CSS structural pseudo-class and An+B boundary audit

## Goal

Audit supported structural pseudo-classes and the `An+B` formula parser/matcher at edge boundaries. Focus on sibling indexing, reverse indexing, type filtering, `of <selector-list>` filtering, and malformed formulas. Preserve the existing selector subset and avoid broadening into unsupported browser behavior.

## Planned work

- [ ] Review structural pseudo-class behavior for elements, document roots, text nodes, comments, and detached nodes.
- [ ] Add table-driven tests for `:first-child`, `:last-child`, `:only-child`, `*-of-type`, and `:empty` boundaries.
- [ ] Audit `An+B` formula normalization and matching for positive, zero, and negative coefficients/offsets, odd/even, integer-only formulas, and arithmetic boundaries.
- [ ] Audit `:nth-child(... of ...)` and `:nth-last-child(... of ...)` selector-list filtering, nested structural filters, and reverse index calculations.
- [ ] Verify malformed/unbalanced `of` clauses, nested parentheses/brackets/quotes, escaped tokens, and invalid `of` usage on `*-of-type` selectors are rejected consistently.
- [ ] Add regression cases and any Fuzz seeds to root `css_test.go`; do not create a separate CSS test file.
- [ ] Change production code only for reproducible incorrect matching or parser acceptance/rejection.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz before closure.

## Implementation constraints

- Keep all CSS selector tests in root `css_test.go`.
- Keep parser behavior aligned with existing forgiving/strict selector-list rules.
- Do not change public APIs or add unsupported pseudo-classes.
- Record each discovered defect, correction, commit, and validation result here and in the top-level development plan/roadmap.

## Initial source review

Existing coverage includes common structural selectors, `:empty`, basic `An+B` expressions, whitespace normalization, `of` filtering, nested functional filters, and specificity. Stage 149 will concentrate on less-covered formula sign/zero boundaries, malformed nested `of` delimiters, and tree-shape edge cases before modifying production code.
