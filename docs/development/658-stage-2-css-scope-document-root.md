# Stage 658 — CSS :scope document-root selector support

## Plan
- Add standards-aligned document-context support for the `:scope` pseudo-class: the document element is the scope root.
- Verify `:scope` matches exactly the root element, not arbitrary descendants or detached subtrees.
- Cover compound and combinator selectors such as `:scope > body` and `:scope html`, plus `:is()`, `:where()`, `:not()`, and relative `:has()` integration where supported.
- Assert pseudo-class specificity, selector serialization round-trip, stylesheet cascade, and rejection of malformed functional forms.
- Keep regression tests in root `css_test.go`; make the smallest parser/matcher changes in `css.go`.
- Explicitly document that element-scoped query contexts and `@scope` are outside this stage unless the current API already exposes them.

## Acceptance criteria
- The parsed document element matches `:scope`; descendants do not.
- `:scope > body` matches the document body when it is a direct child of the document element.
- Functional pseudo-class composition preserves scope matching and specificity.
- Round-trip serialization and computed styles retain expected behavior.
- Exact-head Go test/vet and bounded CSS fuzz results are archived. CI failures are investigated but do not block unrelated development.

## Progress
- [x] Record plan before implementation.
- [x] Add focused regression tests in root `css_test.go`.
- [x] Implement parser and matcher support in `css.go`.
- [x] Update master plan and roadmap.
- [ ] Verify CI and archive results.


## CI checkpoint
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run `50464948247`).
- [ ] Bounded CSS fuzz workflow `50464948256` remains in progress.


## Fuzz checkpoint
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run `50464948247`).
- [ ] Bounded CSS fuzz run `50464948256` remains in progress; the first three fuzz stages passed, declaration-scanner fuzz was running at last poll.


## Final validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run `50464948247`).
- [x] All five bounded CSS fuzz steps passed (run `50464948256`).
