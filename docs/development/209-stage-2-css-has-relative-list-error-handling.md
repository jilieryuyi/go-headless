# Stage 209 — :has() unforgiving relative lists and nested forgiving branches

## Goal

Verify that `:has()` rejects its entire relative-selector list if any top-level relative branch is invalid, while nested `:is()` and `:where()` continue to discard invalid inner branches according to their forgiving-list semantics.

## Plan and progress

- [x] Inspect `parseCSSRelativeSelectorList`: it validates every top-level branch and returns failure if any branch is malformed.
- [x] Inspect `:has()` matching: invalid relative lists fail the pseudo-class before candidate traversal.
- [x] Add root `css_test.go` regressions proving an invalid top-level `:has()` branch invalidates an otherwise matching branch.
- [x] Add nested `:is()` / `:where()` cases showing inner invalid branches are ignored without invalidating the outer relative selector.
- [ ] Verify full tests/vet, cross-platform CI, and bounded selector Fuzz.

## Constraints

- Keep all CSS selector tests in root `css_test.go`.
- Do not change production code unless tests expose a semantic mismatch.
- Keep the stage record, global plan, and roadmap current.
- CI failures or queue delays must not stop later work.


## Implementation update

- Added `TestCSSHasUnforgivingRelativeSelectorLists` to root `css_test.go`.
- Verifies invalid top-level relative branches invalidate the entire `:has()` argument even when another branch would match.
- Verifies nested `:is()` and `:where()` retain forgiving inner selector-list behavior.
- Test commit: `32f624c4b6c061bfd6570b2c4cf5dd9f7d306950`.
- Exact-head CI has not yet been returned for this commit.


## CI tracking

- Go run [50279801838](https://github.com/jilieryuyi/go-headless/actions/runs/50279801838): Ubuntu passed; Windows was in progress and macOS queued at latest check.
- Fuzz run [50279801787](https://github.com/jilieryuyi/go-headless/actions/runs/50279801787): relative-selector fuzz was in progress at latest check; remaining bounded fuzz steps had not started.
- Stage 209 remains IN PROGRESS pending exact-head test/vet and Fuzz completion.


## Validation update

- Bounded Fuzz run `50279801787` completed successfully, including relative-selector, CSS comment-removal, custom-property cycle, and declaration-scanner fuzz steps.
- Go run `50279801838`: Ubuntu and Windows passed; macOS remained queued at latest check.
