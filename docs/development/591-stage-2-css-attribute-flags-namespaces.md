# Stage 591 — Attribute flags with namespaces

## Goal
Verify attribute value matching flags `i` and `s` compose correctly with namespace-qualified selectors and all supported attribute operators.

## Scope
- Mixed-case values on HTML, SVG, and MathML nodes.
- `i` ASCII-insensitive and `s` sensitive value matching.
- Exact, token, language-prefix, prefix, suffix, and substring operators.
- Namespace filtering and selector specificity must remain independent of value flags.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated namespace/operator/flag matrix tests.
- [ ] Verify HTML/foreign-content name matching remains independent of value flags.
- [ ] Add computed-style cascade and negative cross-namespace assertions.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 592.

## Acceptance
- `i` and `s` affect only attribute value comparison.
- Namespace selectors still constrain which same-local-name attribute may match.
- Attribute specificity remains one class-level component regardless of namespace or flag.
- Computed-style cascade uses the same matching result as direct selector evaluation.

## Status
PLANNED.
