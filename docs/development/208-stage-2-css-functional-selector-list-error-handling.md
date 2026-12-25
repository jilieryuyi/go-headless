# Stage 208 — Forgiving and unforgiving functional selector lists

## Goal

Align functional pseudo-class argument parsing with CSS selector-list error handling. `:is()` and `:where()` use forgiving selector lists; `:not()` uses an unforgiving selector list, so one invalid branch invalidates the entire pseudo-class argument.

## Plan and progress

- [x] Inspect the matcher and locate the existing `parseCSSUnforgivingSelectorList` helper.
- [x] Confirm current `:not()` matching incorrectly calls the forgiving `parseSelectorList`, the same parser used by `:is()` and `:where()`.
- [x] Change `:not()` to reject its entire argument when any branch is invalid.
- [x] Add colocated `css_test.go` regressions for valid branches mixed with invalid branches in `:not()`, `:is()`, and `:where()`.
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


## Implementation update

- Changed `:not()` to call the existing `parseCSSUnforgivingSelectorList` helper. If any argument branch is invalid, the entire pseudo-class now fails to match.
- `:is()` and `:where()` retain forgiving `parseSelectorList` behavior.
- Added `TestCSSNotUsesUnforgivingSelectorLists` in root `css_test.go`, covering invalid combinator, trailing-empty, unsupported-pseudo branches, and valid-list control cases.
- Production commit: `4f5fe04ca759a84a7cad797bdd1731bc0be149d4`.
- Test commit: `69088e70bec779478c7a400527f5fdec80560781`.
- No test execution has been performed locally in this workflow; exact-head CI is pending.


## CI tracking

- Go run [50279439004](https://github.com/jilieryuyi/go-headless/actions/runs/50279439004), triggered by the production/test change series: Ubuntu and Windows tests/vet passed; macOS remained queued at latest check.
- Bounded CSS Fuzz run [50279439093](https://github.com/jilieryuyi/go-headless/actions/runs/50279439093) started; relative-selector fuzz was in progress at latest check.
- Follow-up regression test commit `935dc61d9cd230880d0cd74d9104355d328c6231` additionally covers an unsupported pseudo-class branch. The available run `50279439004` is tied to `69088e70bec779478c7a400527f5fdec80560781`, not this follow-up test commit; exact latest-head validation is therefore still pending.
- Stage 208 remains IN PROGRESS until macOS and Fuzz complete.


## Latest CI recheck

- Go run [50279439004](https://github.com/jilieryuyi/go-headless/actions/runs/50279439004): Ubuntu and Windows passed; macOS remained queued at latest check.
- Fuzz run [50279439093](https://github.com/jilieryuyi/go-headless/actions/runs/50279439093): relative-selector, comment-removal, and custom-property cycle fuzz passed; declaration-scanner fuzz remained in progress.
