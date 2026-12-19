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
- [x] Add three focused regressions in root `css_test.go` (test commit `d897073`): one-to-four component substitution, fallback/invalid values, shorthand-vs-longhand priority, same-rule declaration order, and CSS-wide keyword substitution.
- [x] Defer expansion for declarations containing an actual `var()` function; expand after successful substitution and apply expanded longhands as candidates carrying the original importance, specificity, rule order, and declaration order (`3066040`).
- [ ] Verify exact-head Go CI [50419845862](https://github.com/jilieryuyi/go-headless/actions/runs/50419845862), queued for implementation commit `3066040`. CSS fuzz [50419814489](https://github.com/jilieryuyi/go-headless/actions/runs/50419814489) is in progress on the preceding implementation commit `71963c3`; a fresh fuzz run for `3066040` has not yet appeared. Local Go test/vet have not been run. CI does not block Stage 406.

## Status

IMPLEMENTED; VALIDATION PENDING.
