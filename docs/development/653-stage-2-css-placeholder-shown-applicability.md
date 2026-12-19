# Stage 653 — CSS placeholder-shown applicability and matching

## Plan
- Add regression coverage for the static-markup `:placeholder-shown` behavior already implemented for HTML input and textarea elements.
- Cover eligible text-entry input types, excluded input types, absent/empty/non-empty value attributes, textarea placeholder and text-content behavior, and non-HTML namespace lookalikes.
- Assert direct and functional-pseudo matching, specificity, serialization round-trip, and computed-style cascade.
- Keep all tests in the existing root `css_test.go` beside the CSS implementation's other regression tests.

## Acceptance criteria
- Match sets distinguish eligible and ineligible controls using the documented static DOM representation.
- Functional selector wrappers preserve matching and specificity semantics.
- Serialization round-trips retain behavior.
- Computed styles demonstrate that the pseudo-class participates in the cascade.
- Exact-head Go test/vet matrix and bounded CSS fuzz workflow are recorded; CI failures do not block subsequent unrelated work.

## Progress
- [x] Plan and acceptance criteria recorded before implementation.
- [ ] Add regression tests in `css_test.go`.
- [ ] Update master plan and roadmap.
- [ ] Verify exact-head CI and bounded CSS fuzz; record results.
