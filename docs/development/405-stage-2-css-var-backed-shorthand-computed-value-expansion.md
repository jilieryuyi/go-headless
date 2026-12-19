# Stage 405 — CSS variable substitution in shorthand declarations

## Goal

Correct the computed-value boundary for supported shorthand declarations containing `var()`. Shorthand grammar must be applied after variable substitution, and expanded longhand candidates must retain the original shorthand's cascade metadata.

## Planned changes

- Add computed-style regressions for `margin: var(--spacing)` where the custom property expands to one, two, three, and four components.
- Cover inline shorthand and stylesheet shorthand, including a shorthand that competes with a separately declared longhand by specificity/source order/`!important`.
- Cover missing/invalid custom properties with fallback values and invalid-at-computed-value behavior.
- Ensure CSS-wide keywords produced by substitution are not reinterpreted as authored `inherit`/`initial`/`unset`.
- Preserve existing eager expansion behavior for declarations without `var()` and for the public `ParseInlineStyle` representation.
- Keep all CSS tests in root `css_test.go`; check duplicate declarations.
- Modify `css.go` only with a narrow regression-backed change.

## Progress

- [x] Audit declaration parsing: `parseCSSDeclarationsWithoutCommentRemoval` eagerly expands shorthand before `var()` resolution, losing the post-substitution component boundaries.
- [x] Audit computed-style candidate collection: shorthand candidates and longhand candidates share importance/specificity/order ranking via `applyCandidate`.
- [ ] Add focused root `css_test.go` regressions for variable-backed shorthand component expansion and cascade interactions.
- [ ] Defer expansion only for variable-backed shorthand declarations, then expand after successful substitution while preserving the original candidate metadata.
- [ ] Record exact-head Go CI and CSS fuzz status; local Go test/vet evidence must be stated separately. CI does not block Stage 406.

## Status

IN PROGRESS.
