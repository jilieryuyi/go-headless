# Stage 655 — CSS indeterminate radio-group ownership boundaries

## Plan
- Extend the existing `:indeterminate` regression coverage with radio-group identity boundaries.
- Verify grouping by non-empty name, tree root, and form owner, including explicit `form` association for controls outside a form subtree.
- Verify checked radios only suppress indeterminacy in their own group; same-name radios owned by another form must not affect the candidate.
- Cover radios without a name and with an empty name, plus SVG lookalikes and progress elements with absent versus present value attributes.
- Exercise direct and functional selectors, specificity, serialization round-trip, and computed-style cascade.
- Keep all CSS tests together in root `css_test.go`; avoid production changes unless tests expose a concrete defect.

## Acceptance criteria
- Radio group boundaries follow the statically represented tree-root/name/form-owner rules.
- A checked radio in another form does not make the candidate determinate.
- Missing/non-empty name behavior is explicit.
- `:indeterminate` excludes non-HTML namespace lookalikes.
- Progress value-attribute presence distinguishes indeterminate from determinate, including an empty present attribute.
- Exact-head Go test/vet and bounded CSS fuzz results are recorded; CI failures do not halt other work.

## Progress
- [x] Record plan before implementation.
- [x] Add focused tests to root `css_test.go`.
- [x] Update master plan and roadmap.
- [ ] Verify CI and archive results.


## CI checkpoint
- [x] Go test and vet steps passed on Ubuntu, macOS, and Windows (run `50464133566`; Windows cleanup was finishing at last poll).
- [ ] Bounded CSS fuzz workflow remains in progress (run `50464133547`).


## Final validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run `50464133566`).
- [x] All five bounded CSS fuzz steps passed (run `50464133547`).
