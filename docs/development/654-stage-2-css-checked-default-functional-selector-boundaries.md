# Stage 654 — CSS checked/default state functional-selector boundaries

## Plan
- Extend regression coverage for the existing HTML `:checked` and `:default` state pseudo-classes through functional and relative selectors.
- Cover checked checkbox/radio controls, selected options, default submit controls, non-default controls, and SVG namespace lookalikes.
- Exercise `:is()`, `:where()`, `:not()`, and relative `:has()`; verify exact match sets, specificity, serialization round-trip, and computed-style cascade.
- Keep tests colocated in root `css_test.go`; do not change production behavior unless a regression demonstrates a concrete defect.

## Acceptance criteria
- HTML checkedness and default-state applicability are distinguished from same-local-name SVG elements.
- Functional and relative selector wrappers preserve matching semantics.
- Specificity and selector serialization round-trips remain stable.
- Computed styles demonstrate cascade integration.
- Record exact-head Go test/vet and bounded CSS fuzz results; CI failures do not block unrelated development.

## Progress
- [x] Record this plan before implementation.
- [ ] Add regression test(s) to root `css_test.go`.
- [ ] Update master plan and roadmap.
- [ ] Verify exact-head CI and bounded CSS fuzz; record outcomes.
