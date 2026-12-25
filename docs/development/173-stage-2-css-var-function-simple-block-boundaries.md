# Stage 173 — CSS var() function simple-block boundaries

## Goal

Make var() function-boundary scanning respect nested CSS simple blocks, so closing parentheses inside square-bracket or curly-brace blocks do not terminate the surrounding var() function prematurely. Keep substitution and custom-property dependency extraction consistent because both use the same scanner.

## Audit findings

- resolveCSSVariablesWithCycle and cssCustomPropertyReferences both locate the matching closing parenthesis with a depth counter.
- The current scan tracks nested parentheses and strings/escapes, but not square-bracket or curly-brace blocks.
- A ) inside a bracketed or braced component-value block can therefore be mistaken for the closing delimiter of the outer var().
- Stage 171 fixed comma splitting to track all three simple-block types, but the matching-boundary scanner has not yet received the same treatment.

## Plan

1. Add root css_test.go regressions for right parentheses inside square/curly blocks, nested blocks, quoted and escaped delimiters, and dependency-reference extraction.
2. Update the shared var() function-end scanner to track parentheses, square brackets, and curly braces while preserving string and escape handling.
3. Verify both substitution and dependency graph extraction use the same boundary.
4. Run Go tests/vet and bounded CSS Fuzz on the exact production head. CI is non-blocking; record queued jobs accurately.

## Progress

- [x] Audited both substitution and dependency scanning; confirmed they duplicate the same incomplete parenthesis-only boundary loop.
- [ ] Add regressions in root css_test.go.
- [x] Extended the existing shared `findCSSFunctionEnd` helper (rather than adding a duplicate) to track parentheses, square brackets, curly braces, strings, and complete CSS escapes. Both variable substitution and dependency extraction now use the same boundary logic (production commit `df595f74`).
- [x] Exact production head `df595f74`: Ubuntu and Windows tests passed; bounded CSS Fuzz passed in run `50260810468`; macOS remained queued. The earlier `ec3efb1e` run exposed a duplicate helper name; the corrected commit reuses the repository's existing scanner.
