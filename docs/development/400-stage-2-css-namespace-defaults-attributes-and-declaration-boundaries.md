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
- [x] Add colocated default/explicit-empty/wildcard element namespace tests in root `css_test.go` (`253ae4c`).
- [x] Add attribute namespace matrix under a default element namespace, including unprefixed, explicit empty, wildcard, and prefixed attributes.
- [x] Add duplicate prefix/default namespace rebinding and late-declaration boundary regressions.
- [x] Existing namespace declaration snapshots and matching behavior satisfy the new regressions; no implementation change was required.
- [ ] Record exact-head Go CI, CSS fuzz, focused/full tests, and vet. CSS fuzz run [50418660918](https://github.com/jilieryuyi/go-headless/actions/runs/50418660918) is in progress; CI does not block Stage 401.

## Status

IMPLEMENTED; VALIDATION PENDING.
