# Stage 208 — Forgiving and unforgiving functional selector lists

## Goal

Align functional pseudo-class argument parsing with CSS selector-list error handling. `:is()` and `:where()` use forgiving selector lists; `:not()` uses an unforgiving selector list, so one invalid branch invalidates the entire pseudo-class argument.

## Plan and progress

- [x] Inspect the matcher and locate the existing `parseCSSUnforgivingSelectorList` helper.
- [x] Confirm current `:not()` matching incorrectly calls the forgiving `parseSelectorList`, the same parser used by `:is()` and `:where()`.
- [ ] Change `:not()` to reject its entire argument when any branch is invalid.
- [ ] Add colocated `css_test.go` regressions for valid branches mixed with invalid branches in `:not()`, `:is()`, and `:where()`.
- [ ] Verify full tests/vet, cross-platform CI, and bounded selector Fuzz.

## Expected semantics

- `:not(.blocked, >)` is invalid as a whole and must not match.
- `:is(.child, >)` ignores the invalid branch and can still match `.child`.
- `:where(.child, >)` has the same forgiving matching behavior as `:is()`.

## Constraints

- Keep CSS tests in root `css_test.go`.
- Keep the production change minimal and scoped to functional pseudo argument parsing.
- Update global plan, roadmap, and this record as implementation and validation progress.
- CI failures or queue delays must not stop later development.
