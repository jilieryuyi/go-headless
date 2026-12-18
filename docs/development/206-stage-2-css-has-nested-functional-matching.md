# Stage 206 — CSS :has() relative matching with nested functional pseudo-classes

## Goal

Exercise DOM matching for relative selectors inside `:has()` when a compound selector contains nested `:is()`, `:not()`, or `:where()`. Stage 205 covers specificity only; this stage covers actual matching, false positives, and authored/normalized selector equivalence.

## Plan and progress

- [x] Inspect `matchesCSSCompound`: `:is()`/`:where()` parse selector-list arguments and `:not()` rejects a node matching any parsed argument.
- [x] Inspect `matchesCSSHas` and relative selector traversal; no production defect is established by inspection alone.
- [ ] Add colocated DOM-matching regressions to root `css_test.go` for nested `:is()`, `:not()`, and `:where()` in `:has()` branches.
- [ ] Cover negative cases and authored/normalized selector equivalence.
- [ ] Verify focused/full Go tests, vet, three-platform CI, and bounded selector Fuzz.

## Constraints

- Keep CSS selector tests and fuzz targets in root `css_test.go`.
- Change `css.go` only if a new regression demonstrates an implementation defect.
- Maintain incremental stage records and update the global plan and roadmap.
- CI failures or queue delays must not stop further development.

## Initial investigation

The matcher supports these nested functional pseudo-classes within a compound: `:not()`, `:is()`, and `:where()`. Existing Stage 205 assertions validate specificity but do not establish that the nested branches select the intended DOM nodes when evaluated inside a `:has()` relative selector.

## Verification

Pending implementation and exact-head CI.
