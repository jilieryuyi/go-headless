# Stage 209 — :has() unforgiving relative lists and nested forgiving branches

## Goal

Verify that `:has()` rejects its entire relative-selector list if any top-level relative branch is invalid, while nested `:is()` and `:where()` continue to discard invalid inner branches according to their forgiving-list semantics.

## Plan and progress

- [x] Inspect `parseCSSRelativeSelectorList`: it validates every top-level branch and returns failure if any branch is malformed.
- [x] Inspect `:has()` matching: invalid relative lists fail the pseudo-class before candidate traversal.
- [ ] Add root `css_test.go` regressions proving an invalid top-level `:has()` branch invalidates an otherwise matching branch.
- [ ] Add nested `:is()` / `:where()` cases showing inner invalid branches are ignored without invalidating the outer relative selector.
- [ ] Verify full tests/vet, cross-platform CI, and bounded selector Fuzz.

## Constraints

- Keep all CSS selector tests in root `css_test.go`.
- Do not change production code unless tests expose a semantic mismatch.
- Keep the stage record, global plan, and roadmap current.
- CI failures or queue delays must not stop later work.
