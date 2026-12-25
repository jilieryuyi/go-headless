# Stage 700 — Unforgiving :not() selector lists in mixed :has() sibling branches

**Status: IN PROGRESS**

## Context

Stages 697–699 cover forgiving nested `:is()` and `:where()` lists within mixed adjacent/general-sibling `:has()` branches. The complementary contract is that `:not()` takes an unforgiving selector list: an empty or invalid alternative invalidates the containing selector instead of being silently discarded.

## Scope and acceptance criteria

- [ ] Cover a mixed adjacent- and general-sibling `:has()` list with valid multi-branch nested `:not()` arguments.
- [ ] Verify matching excludes candidates matching any `:not()` alternative and accepts candidates matching none.
- [ ] Verify an empty/invalid alternative inside `:not()` invalidates the containing `:has()` selector.
- [x] Verify `:not()` adopts the maximum argument specificity through `:has()`.
- [x] Verify cascade precedence and serialization round-trip/idempotence.
- [ ] Keep regressions in root `css_test.go`; change `css.go` only for a demonstrated defect.
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows in run `50470883988`.
- [x] Bounded CSS relative-selector fuzz passed in run `50470883971`.

## Implementation plan

1. Inspect `parseCSSUnforgivingSelectorList`, `:not()` normalization/matching, and specificity propagation through `:has()`.
2. Add focused positive/negative fixtures for both sibling combinators to root `css_test.go`.
3. Add invalid-list rejection and cascade/specificity/serialization assertions.
4. Run exact-head Go test/vet and CSS fuzz; do not block subsequent increments on CI delays.
5. Update the total plan, roadmap, and this record with exact outcomes.

## Progress

- [x] Stage scope recorded before implementation.
- [x] Added `TestCSSHasMixedSiblingListUsesUnforgivingNotAlternatives` to root `css_test.go` (test commit `c9f326c5872a3e6a37757151b2f2966ca01fae58`).
- [x] Source audit confirmed `:not()` uses `parseCSSUnforgivingSelectorList`, matching rejects excluded candidates, and specificity is propagated through `:has()`; no production change made before verification.
- [x] Initial Go run `50470656511` exposed an incorrect expected specificity in the new test (the outer `#subject` adds a second ID); corrected the expectation in follow-up commit `7313c61456f58ba07d6201769e5077b4c947ec1c`.
- [x] Corrected-head Go run `50470883988` passed on all three platforms; CSS fuzz run `50470883971` passed.
- [x] Stage accepted.
