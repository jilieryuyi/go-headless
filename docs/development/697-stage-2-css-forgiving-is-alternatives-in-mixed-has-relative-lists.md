# Stage 697 — Forgiving :is() alternatives in mixed :has() relative-selector lists

**Status: IN PROGRESS**

## Context

Stages 694–696 cover nested functional selectors in sibling-relative `:has()` branches and fallback matching. This increment checks the boundary between two different list grammars: nested `:is()` arguments are forgiving, while the top-level relative-selector list passed to `:has()` is unforgiving.

## Scope and acceptance criteria

- [ ] Add a mixed relative list containing adjacent-sibling (`+`) and general-sibling (`~`) branches.
- [ ] Put syntactically invalid alternatives beside valid alternatives inside each nested `:is()`; invalid alternatives must be discarded without invalidating the containing branch.
- [ ] Verify valid alternatives match in both sibling regions, and negative fixtures do not match when no valid alternative matches.
- [ ] Verify an invalid top-level `:has()` relative-list branch still invalidates the entire functional selector.
- [ ] Verify `:has()` maximum specificity is calculated from the surviving valid alternatives.
- [ ] Verify cascade precedence and selector serialization round-trip/idempotence.
- [ ] Keep tests beside the CSS implementation in root `css_test.go`.
- [ ] Record exact-head Go test/vet and bounded CSS fuzz outcomes independently.

## Implementation plan

1. Inspect the current `:is()` normalizer, relative-selector-list parser, matcher, specificity calculator, and serializer.
2. Add focused regression fixtures to root `css_test.go`.
3. Run the relevant CI workflows; if a failure exposes a code defect, fix it in `css.go` and retain the regression.
4. Update this record, `docs/development/000-development-plan.md`, and `docs/roadmap.md` with results and the next increment.

## Progress

- [x] Stage scope recorded before implementation.
- [x] Added `TestCSSHasMixedSiblingListUsesForgivingIsAlternatives` to root `css_test.go` (test commit `cef801d097361010bcce88a3b9e70a13266ebcd8`).
- [x] Initial implementation audit found the existing forgiving `:is()` parser and unforgiving `:has()` relative-list parser already express the intended split; no production change made before verification.
- [x] Exact-head Go test/vet passed on Ubuntu, macOS, and Windows in run `50470243161` for test commit `cef801d097361010bcce88a3b9e70a13266ebcd8`.
- [x] Bounded CSS relative-selector fuzz run `50470243182` completed successfully.
- [x] Stage accepted; Go test/vet and CSS fuzz both passed.
- [x] Stage accepted.
