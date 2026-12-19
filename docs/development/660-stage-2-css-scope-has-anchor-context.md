# Stage 660 — CSS :scope anchor semantics inside :has()

## Plan
- Correct the contextual meaning of `:scope` when it appears in a relative selector evaluated by `:has()`.
- In a `:has()` argument, the anchor element is the scope element; it is not always the document element.
- Cover child, descendant, and adjacent-sibling relative selectors such as `:has(:scope > .child)`, `:has(:scope .descendant)`, and `:has(:scope + .sibling)`, while ensuring sibling and non-anchor candidates do not become the scope.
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
- [x] Add focused regression tests in root `css_test.go`.
- [x] Implement contextual scope matching in relative selectors.
- [x] Update master plan and roadmap.
- [ ] Verify CI and archive results.


## CI failure and correction log
- [x] Initial Go run `50465479995` failed on all three platforms: the descendant-relative selector `:has(:scope .deep)` could not match its anchor because the matcher stopped at the synthetic anchor boundary before evaluating the explicit `:scope` compound.
- [x] Updated `matchesCSSRelativeSelector` to evaluate the explicit `:scope` compound against the `:has()` anchor at that boundary (commit `da77806`).
- [ ] Corrected-head Go test/vet and bounded CSS fuzz validation pending.


## Follow-up CI correction log
- [x] Corrected-head Go run `50465673816` passed on all three platforms for child and descendant scope-anchor cases.
- [x] Added adjacent-sibling coverage `:has(:scope + .sibling)`; run `50465790011` then exposed that `:has()` region classification still treated the synthetic descendant combinator as the effective leading combinator.
- [x] Updated region classification to use the combinator after the explicit leading `:scope` compound (commit `0838710`).
- [ ] Exact-head Go/vet run `50465913074` and CSS fuzz run `50465913086` are in progress.


## Corrected-head validation checkpoint
- [x] Go test/vet passed on Ubuntu, macOS, and Windows after child, descendant, and adjacent-sibling scope-anchor fixes (run `50465913074`).
- [ ] Bounded CSS fuzz run `50465913086` remains in progress.
