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
- [x] Add regression tests in `css_test.go`.
- [x] Update master plan and roadmap.
- [x] Exact-head Go test/vet passed on Ubuntu, macOS, and Windows (run `50463822337`).
- [ ] Bounded CSS fuzz workflow still running (run `50463793096`).


## CI failure and correction log
- First Ubuntu run `50463719293` exposed a fixture expectation error: the direct `input:placeholder-shown` selector correctly matched the additional eligible `#scoped-empty` fixture, but that ID was omitted from the expected set.
- [x] Corrected the expected match set in `css_test.go` (commit `22aa50c`); no production behavior change was needed.
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run `50463822337`).
- [ ] Bounded CSS fuzz workflow still running (run `50463793096`).


## Final validation
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run `50463822337`).
- [x] All five bounded CSS fuzz steps passed (run `50463793096`).
