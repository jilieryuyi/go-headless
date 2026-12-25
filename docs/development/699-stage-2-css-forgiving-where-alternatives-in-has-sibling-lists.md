# Stage 699 — Forgiving :where() alternatives in mixed :has() sibling lists

**Status: IN PROGRESS**

## Context

Stage 697 validates forgiving nested `:is()` alternatives inside mixed sibling-relative `:has()` lists. The parallel `:where()` grammar must discard invalid alternatives too, but unlike `:is()`, every argument contributes zero specificity.

## Scope and acceptance criteria

- [ ] Cover adjacent- and general-sibling relative branches containing nested `:where()` with one valid and one invalid alternative.
- [ ] Verify each surviving valid alternative matches and nonmatching subjects remain false.
- [ ] Verify nested `:where()` contributes zero specificity through `:has()`.
- [ ] Verify cascade precedence, serialization round-trip/idempotence, and stable specificity after serialization.
- [ ] Keep regressions in root `css_test.go`; change `css.go` only for a demonstrated defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.

## Implementation plan

1. Inspect `:where()` normalization, matching, and specificity propagation through `:has()`.
2. Add focused positive/negative mixed-sibling fixtures to root `css_test.go`.
3. Run Go test/vet and CSS relative-selector fuzz; fix only reproduced defects.
4. Update the plan, roadmap, and this record with exact-head results.

## Progress

- [x] Stage scope recorded before implementation.
- [x] Added `TestCSSHasMixedSiblingListUsesForgivingWhereAlternatives` to root `css_test.go` (test commit `a36bda6763b5cd4dabb42c1e8487b83493b3e0d6`).
- [x] Existing normalization/matching/specificity audit showed the expected forgiving `:where()` path; no production change made before verification.
- [x] Exact-head Go test/vet passed on Ubuntu, macOS, and Windows in run `50470435969`.
- [x] Bounded CSS relative-selector fuzz run `50470435898` completed successfully.
- [x] Stage accepted.
