# Stage 660 — CSS :scope anchor semantics inside :has()

## Plan
- Correct the contextual meaning of `:scope` when it appears in a relative selector evaluated by `:has()`.
- In a `:has()` argument, the anchor element is the scope element; it is not always the document element.
- Cover direct relative selectors such as `:has(:scope > .child)` and `:has(:scope .descendant)`, while ensuring sibling and non-anchor candidates do not become the scope.
- Preserve document-root `:scope` behavior outside `:has()`.
- Verify specificity, serialization round-trip, and computed-style cascade; keep tests in root `css_test.go`.
- Avoid broad query-context or `@scope` changes in this stage.

## Acceptance criteria
- An element matches `:has(:scope > .child)` when the explicit scope compound refers to that same anchor and the child relation holds.
- An unrelated descendant cannot satisfy the scope compound.
- Document-root `:scope` behavior remains unchanged.
- Functional composition and selector serialization preserve matching and specificity.
- Exact-head Go test/vet and bounded CSS fuzz results are archived; CI failures do not block further work.

## Progress
- [x] Record plan before implementation.
- [ ] Add focused regression tests in root `css_test.go`.
- [ ] Implement contextual scope matching in relative selectors.
- [ ] Update master plan and roadmap.
- [ ] Verify CI and archive results.
