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

- [x] Added `TestCSSFallbackOnlyCyclesRecoverAcrossInheritanceAndOverrides` with a root, cyclic middle element, inherited leaf, local override, and unaffected sibling.
- [x] The cycle-closing reference is nested only in a fallback (`--tone: var(--missing, var(--accent))`); the other edge uses escaped/comment-elided `v\\61/**/r(--tone)`.
- [x] Assertions cover custom-property values and ordinary computed-style consumers at each inheritance boundary.
- [x] Code review found no implementation mismatch requiring a production change; the existing per-element cycle graph and inherited-value recovery are now covered together.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Go [50432248721](https://github.com/jilieryuyi/go-headless/actions/runs/50432248721) queued on exact implementation/test head `08d79e69d961a266667d7768533c985f2f772ff6`.
- [ ] CSS fuzz [50432248666](https://github.com/jilieryuyi/go-headless/actions/runs/50432248666) in progress on that exact head.

## Status

IMPLEMENTED; VALIDATION PENDING.
