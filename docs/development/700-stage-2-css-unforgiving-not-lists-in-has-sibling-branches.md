# Stage 700 — Unforgiving :not() selector lists in mixed :has() sibling branches

**Status: IN PROGRESS**

## Context

Stages 697–699 cover forgiving nested `:is()` and `:where()` lists within mixed adjacent/general-sibling `:has()` branches. The complementary contract is that `:not()` takes an unforgiving selector list: an empty or invalid alternative invalidates the containing selector instead of being silently discarded.

## Scope and acceptance criteria

- [ ] Cover a mixed adjacent- and general-sibling `:has()` list with valid multi-branch nested `:not()` arguments.
- [ ] Verify matching excludes candidates matching any `:not()` alternative and accepts candidates matching none.
- [ ] Verify an empty/invalid alternative inside `:not()` invalidates the containing `:has()` selector.
- [ ] Verify `:not()` adopts the maximum argument specificity through `:has()`.
- [ ] Verify cascade precedence and serialization round-trip/idempotence.
- [ ] Keep regressions in root `css_test.go`; change `css.go` only for a demonstrated defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.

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
- [ ] Exact-head Go test/vet and CSS fuzz results recorded; Go run `50470656511` is queued and CSS fuzz run `50470656448` is in progress.
- [ ] Stage accepted.
