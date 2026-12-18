# Stage 206 — CSS :has() relative matching with nested functional pseudo-classes

## Goal

Exercise DOM matching for relative selectors inside `:has()` when a compound selector contains nested `:is()`, `:not()`, or `:where()`. Stage 205 covers specificity only; this stage covers actual matching, false positives, and authored/normalized selector equivalence.

## Plan and progress

- [x] Inspect `matchesCSSCompound`: `:is()`/`:where()` parse selector-list arguments and `:not()` rejects a node matching any parsed argument.
- [x] Inspect `matchesCSSHas` and relative selector traversal; no production defect is established by inspection alone.
- [x] Add colocated DOM-matching regressions to root `css_test.go` for nested `:is()`, `:not()`, and `:where()` in `:has()` branches.
- [x] Cover negative cases and authored/normalized selector equivalence.
- [ ] Verify focused/full Go tests, vet, three-platform CI, and bounded selector Fuzz.

## Constraints

- Keep CSS selector tests and fuzz targets in root `css_test.go`.
- Change `css.go` only if a new regression demonstrates an implementation defect.
- Maintain incremental stage records and update the global plan and roadmap.
- CI failures or queue delays must not stop further development.

## Initial investigation

The matcher supports these nested functional pseudo-classes within a compound: `:not()`, `:is()`, and `:where()`. Existing Stage 205 assertions validate specificity but do not establish that the nested branches select the intended DOM nodes when evaluated inside a `:has()` relative selector.

## Verification

- Implementation commit: `1dc2c1a72c3e43c6d02f8b7cb1f15bb0b90b91e1`.
- Bounded selector/dependency Fuzz run [50278950302](https://github.com/jilieryuyi/go-headless/actions/runs/50278950302) includes the Stage 206 regression commit; relative-selector fuzz passed, remaining bounded fuzz steps were still in progress at latest check.
- This Fuzz run does not establish full Go test/vet success; exact-head cross-platform test/vet evidence remains pending.
- Stage 206 remains IN PROGRESS.


## Implementation update

- Added `TestCSSHasNestedFunctionalPseudoMatching` to root `css_test.go`.
- Covers positive and negative matching for nested `:is()`, `:not()`, and `:where()` within `:has()` relative descendant selectors.
- Each case checks both the authored selector and `serializeCSSSelectorList` output.
- No production code changed; no behavior defect has yet been demonstrated.
- Test commit: `1dc2c1a72c3e43c6d02f8b7cb1f15bb0b90b91e1`.

## CI tracking

- CSS selector/dependency Fuzz run [50278950302](https://github.com/jilieryuyi/go-headless/actions/runs/50278950302) was queued at last check.
- The previous exact-head Fuzz run [50278474185](https://github.com/jilieryuyi/go-headless/actions/runs/50278474185) completed successfully, including relative-selector, comment-removal, custom-property cycle, and declaration-scanner fuzz steps.
- The preceding Go run [50278669214](https://github.com/jilieryuyi/go-headless/actions/runs/50278669214) passed Ubuntu and Windows; macOS remained queued. This run predates Stage 206's matching regression.
- Stage 206 remains IN PROGRESS pending exact-head verification.
