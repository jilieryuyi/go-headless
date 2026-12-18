# Stage 171 — CSS var() fallback simple-block boundaries

## Goal

Split the first `var()` argument from its fallback only at a top-level comma. Commas inside nested CSS simple blocks (`()`, `[]`, and `{}`), strings, and escaped characters must remain part of the fallback token stream.

## Audit findings

- `splitCSSVarArguments` currently tracks parentheses and quotes, but not square-bracket or curly-brace simple blocks.
- A fallback such as `var(--missing, [a,b])` is therefore truncated at the comma inside the bracket block.
- The existing variable resolver and dependency scanner already handle nested parentheses; this stage aligns argument splitting with CSS simple-block nesting.

## Plan

1. Add regressions for commas inside square brackets, curly braces, nested functions, quoted strings, and escaped commas.
2. Extend the argument splitter to track all three simple-block delimiter pairs while honoring CSS escapes with `consumeCSSEscape`.
3. Verify missing-property fallback substitution and dependency extraction for nested fallback references.
4. Keep tests in root `css_test.go`; validate exact production head with tests/vet and bounded CSS Fuzz. CI remains non-blocking.

## Progress

- [x] Audit confirmed square/curly block nesting is not tracked by the current argument splitter.
- [ ] Add focused splitter and resolver regressions in root `css_test.go`.
- [ ] Track parentheses, brackets, and braces and consume full CSS escapes.
- [ ] Validate exact production head and record platform/Fuzz results.
