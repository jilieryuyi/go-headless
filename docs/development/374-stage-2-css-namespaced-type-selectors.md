# Stage 374 — CSS namespace-qualified type selectors

## Goal

Audit and implement CSS namespace-qualified type selectors in the selector engine, including default, explicit-prefix, wildcard, and no-namespace forms. Keep namespace URI resolution explicit and avoid confusing CSS namespace prefixes with literal element names.

## Planned changes

- Audit selector tokenization, compound selector parsing, stylesheet at-rule handling, and DOM namespace values.
- Define the supported namespace declaration/resolution model before implementation; do not hardcode arbitrary user prefixes to namespace URIs.
- Implement and test supported forms: `prefix|type`, `*|type`, `|type`, and `prefix|*` as appropriate to the engine's stylesheet context.
- Preserve ordinary unqualified type-selector behavior and universal selector semantics.
- Add colocated direct-DOM and stylesheet regressions in `css_test.go`.
- Run exact-head Go CI and CSS fuzzing; queued or failing CI does not block Stage 375.

## Progress

- [x] Audit current matcher: `matchesCSSCompound` treats the entire pre-pseudo/type prefix as a local name and does not resolve CSS namespace prefixes.
- [x] Audit stylesheet at-rule handling: no `@namespace` processing is currently present in `css.go`.
- [ ] Design namespace declaration storage and stylesheet scope/resolution semantics.
- [ ] Implement namespace-qualified type and universal selectors.
- [ ] Add colocated selector and namespace declaration regressions.
- [ ] Verify exact-head Ubuntu, Windows, and macOS CI plus CSS fuzz workflow; CI does not block Stage 375.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
