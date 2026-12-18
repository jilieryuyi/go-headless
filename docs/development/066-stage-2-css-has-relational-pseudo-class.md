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

- Initial Ubuntu CI exposed two implementation defects: synthetic-anchor serialization was being repeated when normalizing `:has()` arguments, and the final relative combinator did not consistently verify the anchor relationship. Both defects were corrected in follow-up commits.
- Exact-head cross-platform `go test` and `go vet` verification is pending. The initial failing run tested the earlier Stage 066 commit; the latest corrected head must pass a fresh run before acceptance.

## Follow-up

Review edge cases around nested relational functions and selector-list parsing after CI. Keep the supported subset explicit.
