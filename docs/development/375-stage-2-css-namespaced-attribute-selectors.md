# Stage 375 — CSS namespace-qualified attribute selectors

## Goal

Implement namespace-aware CSS attribute selectors without regressing existing attribute operators, escaped names, or HTML / foreign-content attribute-name matching.

## Audit findings

- `parseCSSAttributeSelector` currently parses one unqualified attribute name and treats `|=` as the dash-match operator.
- `matchesCSSAttributeSelector` has no stylesheet namespace context and currently compares decoded attribute names without an explicit namespace constraint.
- `x/net/html` represents namespaced attributes through `xhtml.Attribute.Namespace`; HTML foreign-content parsing may use conventional namespace labels such as `xlink` / `xml`, so URI-to-node-namespace handling must be explicit and tested rather than assumed.
- Stage 374's selector parser now recognizes a namespace pipe only in a leading type-selector name. Attribute selector parsing must handle namespace pipes inside brackets without confusing them with `|=`.

## Planned changes

- Extend attribute-selector parsing to distinguish `prefix|attr`, `*|attr`, and `|attr` from the `|=` operator.
- Resolve prefixes using the containing stylesheet rule's namespace snapshot; unresolved prefixes must not match.
- Define matching semantics for no-namespace attributes, wildcard namespaces, and known `x/net/html` namespace labels; preserve support for direct DOM nodes whose attribute namespace is stored as a URI.
- Keep unqualified attribute selectors in the no-namespace attribute namespace; default element namespaces must not implicitly qualify attributes.
- Propagate stylesheet namespace context into attribute selectors nested in `:not()`, `:is()`, `:where()`, and `:has()`.
- Add colocated tests in `css_test.go` for namespace-qualified attributes, mixed namespace elements, `|=` coexistence, escaped pipes, and HTML / SVG / MathML cases.
- Run exact-head Go CI and CSS fuzzing; CI failures or queued jobs do not block Stage 376.

## Progress

- [x] Audit existing attribute parser and matcher.
- [ ] Define and implement attribute namespace parsing and resolution.
- [ ] Add colocated namespace-qualified attribute selector regressions.
- [ ] Verify exact-head cross-platform Go CI and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; implementation has not started.
