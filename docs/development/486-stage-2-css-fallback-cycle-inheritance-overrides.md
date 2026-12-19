# Stage 486 — Validate fallback-only cycles across inheritance and local overrides

## Goal

Exercise the custom-property cycle graph and computed-value recovery together across a multi-level inheritance tree. In particular, a reference that appears only inside a `var()` fallback must still create a dependency edge, cyclic local declarations must revert to inherited computed values, and a descendant that overrides the cycle members must resolve independently without contaminating siblings.

## Planned changes

- Add a stylesheet/computed-style integration test with a root providing inherited custom-property values, a middle element whose cycle is introduced only by a nested fallback reference, a leaf inheriting the recovered values, an overriding descendant, and an unaffected sibling.
- Use comment-elided and escaped `var()` identifiers in the nested fallback and dependency edge to cover the preceding scanner work in the inheritance scenario.
- Assert both custom-property computed values and ordinary property consumers at each inheritance boundary.
- If a mismatch is demonstrated, fix the smallest relevant cycle/inheritance path; otherwise retain the implementation and record the regression coverage.
- Keep implementation and tests together in root `css.go` / `css_test.go`.
- Record focused/full tests, vet, and exact-head CI independently; CI does not block Stage 487.

## Progress

- [ ] Add multi-level inheritance integration coverage for fallback-only cycle edges.
- [ ] Verify cycle-member recovery, descendant overrides, and sibling isolation.
- [ ] Fix any demonstrated implementation mismatch.
- [ ] Record validation and exact-head CI.

## Status

PLANNED.
