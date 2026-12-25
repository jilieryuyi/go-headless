# Stage 657 — CSS :lang attribute precedence and inheritance boundaries

## Plan
- Clarify language selection when an element carries both HTML `lang` and XML `xml:lang` attributes.
- Verify HTML `lang` precedence independent of source attribute order, with inherited XML language used only when the current element has no HTML language declaration.
- Cover nearest-ancestor inheritance, explicit empty declarations stopping inheritance, case-insensitive language matching, and namespace lookalikes.
- Exercise direct and functional `:lang()` selectors, specificity, serialization round-trip, and computed-style cascade.
- Add regression tests first; adjust production logic only if they demonstrate a defect. Keep tests in root `css_test.go`.

## Acceptance criteria
- Same-element `lang` wins over `xml:lang` regardless of attribute order.
- A nearer XML language declaration overrides a more distant ancestor declaration when no same-element HTML `lang` exists.
- Explicit empty language blocks inheritance.
- Namespace lookalikes do not acquire HTML language semantics accidentally.
- Exact-head Go test/vet and bounded CSS fuzz results are recorded; CI failures do not stop other work.

## Progress
- [x] Record plan before implementation.
- [x] Add focused tests to root `css_test.go`.
- [ ] Fix any proven implementation defect.
- [ ] Update master plan and roadmap.
- [ ] Verify CI and archive results.


## Implementation and CI checkpoint
- [x] Regression coverage confirms HTML `lang` takes precedence over same-element `xml:lang` for both tested attribute orders.
- [x] Nearest-ancestor XML language inheritance and explicit empty HTML language behavior pass on Ubuntu and Windows in run `50464464109`.
- [x] No production code change was needed for Stage 657.
- [ ] macOS Go test/vet is still in progress in run `50464464109`.
- [ ] Bounded CSS fuzz run `50464464122` is still in progress.


## Go test/vet result
- [x] Language precedence/inheritance regression tests and full Go test/vet steps passed on Ubuntu, macOS, and Windows (run `50464464109`).
- [x] No production change was needed.
- [ ] Bounded CSS fuzz run `50464464122` remains in progress.


## Final validation
- [x] Language precedence/inheritance tests and Go test/vet passed on Ubuntu, macOS, and Windows (run `50464464109`).
- [x] No production change was required.
- [x] All five bounded CSS fuzz steps passed (run `50464464122`).
