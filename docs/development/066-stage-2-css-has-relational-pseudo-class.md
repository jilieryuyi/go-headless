# Stage 066 — CSS :has() relational pseudo-class

## Goal

Add bounded support for the CSS `:has()` relational pseudo-class without claiming full Selectors Level 4 conformance.

## Implementation

- Parse relative selector branches, supporting implicit descendant relations and explicit child (`>`), adjacent sibling (`+`), and general sibling (`~`) relations.
- Match the relative chain from the candidate element back to the anchor so a match cannot escape the anchor's relationship boundary.
- Reject empty and malformed relative selector lists.
- Apply the maximum specificity of the relative selector arguments.
- Keep implementation in `css.go` and regression tests in the adjacent `css_test.go`.

## Regression coverage

`TestCSSHasRelationalPseudoClass` covers descendant and complex descendant matching, direct-child boundaries, adjacent/general sibling matching, malformed lists, and cascade specificity.

## Verification

- Initial CI exposed implementation defects in synthetic-anchor serialization and final anchor-relation matching; both were corrected. A subsequent macOS run identified an incorrect test expectation for general-sibling semantics (the earlier matching anchor is also valid); the regression expectation has been corrected.
- Exact-head cross-platform `go test` and `go vet` verification is pending. The initial failing run tested the earlier Stage 066 commit; the latest corrected head must pass a fresh run before acceptance.

## Follow-up

Review edge cases around nested relational functions and selector-list parsing after CI. Keep the supported subset explicit.
