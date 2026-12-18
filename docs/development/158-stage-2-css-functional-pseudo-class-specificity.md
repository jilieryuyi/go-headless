# Stage 158 — CSS functional pseudo-class specificity boundaries

## Goal

Verify that functional pseudo-class arguments contribute the correct specificity to the cascade: `:where()` contributes zero, `:is()`/`:not()`/`:has()` contribute the maximum argument specificity, and `:nth-child(... of ...)` adds the maximum selector-list specificity to its pseudo-class specificity.

## Plan

1. Audit `cssCompoundSpecificity`, selector-list maximum calculation, and relative-selector specificity.
2. Add one grouped computed-style regression test in root `css_test.go`.
3. Run focused tests, cross-platform tests/vet, and bounded CSS Fuzz.
4. Fix only reproducible defects and update the development plan and roadmap with validation evidence.

## Progress

Audited the current implementation and added `TestCSSFunctionalPseudoClassSpecificityUsesMaximumArgument`. The test contrasts each functional pseudo-class against a competing class selector so the winning declaration demonstrates its specificity contribution. No production code change is made without a failing regression.

## Validation

- [x] Ubuntu and Windows Go tests/vet passed on test commit `b12d20af523c7e0238a0c85e46a88fa5ed3cef92` (workflow run `50254471495`).
- [ ] macOS Go tests/vet remains queued in run `50254853358` for exact test head `41de75eb37a011452a2165b4deb222e883a0eac7`; Ubuntu and Windows passed.
- [x] Bounded CSS Fuzz passed on exact test head in run `50254853188`.
- [ ] Stage closure requires macOS and Fuzz completion.


### Test fixture refinement

A review found the initial `:has()` assertion could pass because the outer selector itself contained an ID, independently of the argument specificity. The fixture now compares `#has-target` against `.has-target:has(> #child)`, so the latter wins only when the maximum specificity of the `:has()` argument is included. This is a test-quality correction, not a production-code change.
