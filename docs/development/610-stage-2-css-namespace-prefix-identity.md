# Stage 610 — CSS namespace prefix identity and at-rule boundaries

**Status: PLANNED**

## Objective
Resolve namespace declaration edge cases surfaced by exact-head CI: escaped prefix aliases must share the same decoded binding identity, and comments must preserve CSS token boundaries in `@namespace` preludes.

## Evidence
The Go matrix has reported:
- `TestCSSNamespaceAtRuleCommentBoundariesPreservePreludeTokens`: a quoted URI token is not associated with the expected prefix when a comment separates tokens.
- `TestCSSNamespaceEscapedPrefixAliasesShareBindingIdentity`: redeclaring an escaped spelling does not update the same decoded namespace prefix.
- Related prefixed and default namespace propagation cases inside functional selectors and `:has()`.

## Plan
- [ ] Inspect `stripCSSComments`, `parseCSSNamespaceAtRule`, and namespace map key normalization.
- [ ] Add/retain focused tests for escaped and plain prefix aliases, comment-as-token-separator behavior, and redeclaration order.
- [ ] Normalize prefix identity exactly once after CSS identifier decoding; preserve required token separation when removing comments.
- [ ] Assert named, default, and nested functional namespace matching, plus parse/serialize/parse stability.
- [ ] Run focused/full tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 611.

## Constraints
- Continue directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Archive decisions and progress in this file, aggregate plan, and roadmap.
