# Stage 400 — CSS namespace defaults, attributes, and declaration boundaries

## Goal

Validate CSS namespace semantics at the edges: default namespaces for type/universal selectors, the deliberate absence of default namespaces on attribute selectors, explicit no-namespace and wildcard namespace forms, and stylesheet namespace declaration ordering/rebinding.

## Planned changes

- Verify default namespace matching for unprefixed type and universal selectors.
- Verify explicit `|name`, `|*`, and `*|name` semantics.
- Verify unprefixed attribute selectors remain in no namespace even when a default element namespace exists.
- Verify `[|attr]`, `[*|attr]`, and prefixed attribute selectors distinguish attribute namespace URIs.
- Verify duplicate prefix/default namespace declarations use the latest valid declaration before rules.
- Verify namespace declarations appearing after a qualified rule do not retroactively bind that rule or become active later.
- Keep all CSS tests in root `css_test.go`.

## Progress

- [x] Audit namespace declaration prelude handling and binding snapshots in `parseCSS`.
- [x] Audit default namespace handling for type/universal selectors and no-default handling for attributes.
- [ ] Add colocated default/explicit-empty/wildcard element namespace tests.
- [ ] Add attribute namespace matrix under a default element namespace.
- [ ] Add duplicate/reordered namespace declaration regressions.
- [ ] Fix any behavior defect exposed by the new tests.
- [ ] Record exact-head Go CI, CSS fuzz, focused/full tests, and vet; CI does not block Stage 401.

## Status

IN PROGRESS.
