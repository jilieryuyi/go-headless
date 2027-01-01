# Stage 591 — Attribute flags with namespaces

## Goal
Verify attribute value matching flags `i` and `s` compose correctly with namespace-qualified selectors and all supported attribute operators.

## Scope
- Mixed-case values on HTML, SVG, and MathML nodes.
- `i` ASCII-insensitive and `s` sensitive value matching.
- Exact, token, language-prefix, prefix, suffix, and substring operators.
- Namespace filtering and selector specificity remain independent of value flags.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute matching flag handling and namespace filtering.
- [x] Added `TestCSSAttributeValueFlagsWithNamespaces` to root `css_test.go`.
- [x] Covered all six operators with mixed-case xlink attribute values and paired `i`/ `s` selectors.
- [x] Covered wildcard and empty namespace behavior under value flags.
- [x] Covered HTML ASCII-insensitive attribute-name matching and MathML case-sensitive attribute-name matching independently of value flags.
- [x] Added computed-style assertions for the six insensitive matches and wildcard namespace match.
- [x] Test commit: `f7da9ebacf96eabb4dc2fa1531f4324103605cef`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet when an execution environment is available. CI failures/queue delays do not block Stage 592.

## Acceptance
- `i` and `s` affect only attribute value comparison.
- Namespace selectors still constrain which same-local-name attribute may match.
- Attribute-name case rules remain HTML/foreign-content specific.
- Computed-style cascade uses the same matching result as direct selector evaluation.

## Status
REGRESSION TEST COMMITTED; CI/LOCAL TEST VALIDATION PENDING.
