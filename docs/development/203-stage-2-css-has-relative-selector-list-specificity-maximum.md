# Stage 203 — CSS :has() relative-selector list specificity maximum

## Goal

Verify that :has() specificity is the lexicographic maximum across all valid relative-selector branches, independent of branch order, and that only authored branch compounds contribute (the synthetic anchor remains excluded).

## Plan and progress

- [x] Inspect `parseCSSRelativeSelectorList` and `maxCSSSelectorListSpecificityFromRelative`; the latter explicitly removes the synthetic anchor before computing each branch's specificity.
- [ ] Add focused multi-branch specificity regressions, including escaped identifiers and reversed branch order, in root `css_test.go`.
- [ ] Run focused/full Go tests and vet, exact-head three-platform CI, and bounded selector Fuzz.
- [ ] Record exact code/test head and CI outcomes; keep this stage open until its own validation completes.

## Constraints

- Keep all CSS selector tests and Fuzz seeds together in root `css_test.go`; implementation remains in `css.go`.
- Do not change production behavior unless the new assertions demonstrate a defect.
- Preserve the current bounded selector support and forgiving/unforgiving parsing distinctions.
- CI failures or queued jobs are recorded but do not block unrelated development.

## Initial audit

Stage 202 covers one relative branch containing an escaped class and ID across child/adjacent-sibling combinators. The implementation parses the relative-selector list, removes the synthetic anchor compound from each branch, then selects the maximum specificity tuple. Multi-branch ordering and the interaction between escaped identifiers and branch maximum selection are not yet directly asserted.

## Verification

Pending regression implementation and exact-head CI.


## Regression implementation

- Added `TestCSSHasRelativeSelectorListSpecificityUsesMaximumBranch` to root `css_test.go`.
- The first case compares an escaped class+ID branch against a branch with two classes; the ID-bearing branch must win lexicographically.
- The second case reverses relative branch order and asserts the identical tuple: one ID, two classes (including the outer `.target`), zero type selectors.
- No production code changed; the audit found an untested contract rather than a confirmed implementation defect.
- Code/test commit: `c871b8b1de4ef424dbcd182e5494a3cef2f57ed3`.
- Exact-head Go workflow [50277857606](https://github.com/jilieryuyi/go-headless/actions/runs/50277857606): Ubuntu and Windows jobs in progress at last check; macOS queued.
- Exact-head bounded CSS selector/dependency Fuzz [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688): workflow in progress; bounded relative-selector fuzz step has not started yet.
- Stage remains IN PROGRESS; CI does not block the next increment.


## CI failure and handoff

- Exact-head bounded Fuzz run [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688) completed with failure in `Run bounded relative-selector fuzzing`; later fuzz steps were skipped.
- The available GitHub job summary does not include the failing fuzz input or stack trace. No root cause is claimed.
- Exact-head Go run [50277857606](https://github.com/jilieryuyi/go-headless/actions/runs/50277857606) was queued at the latest check.
- Follow-up investigation is planned as Stage 204 in [204-stage-2-css-has-relative-selector-fuzz-failure-diagnosis.md](204-stage-2-css-has-relative-selector-fuzz-failure-diagnosis.md).
- Stage 203 remains IN PROGRESS pending exact-head Go tests/vet and bounded Fuzz success. The failure does not block Stage 204 investigation or other development.


## CI diagnosis and correction

- Go run [50277857606](https://github.com/jilieryuyi/go-headless/actions/runs/50277857606) failed on Ubuntu and Windows before tests could compile: `css_test.go:6646:14: illegal character U+005C '\\'`.
- The same malformed Go raw-string prefix prevented the bounded relative-selector Fuzz command in run [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688) from compiling. This was a test-fixture syntax failure, not evidence of a matcher/Fuzz-discovered runtime defect.
- Corrected the two selector literals by removing the accidental backslash before the opening Go raw-string delimiter. Fix commit: `0f651049290a8d0ccfc90d5d7ab5600f918850cf`.
- Revalidation on the corrected head is pending; keep Stage 203 open until exact-head Go tests/vet and bounded Fuzz complete.

- Corrected-head Go run [50278063896](https://github.com/jilieryuyi/go-headless/actions/runs/50278063896): Ubuntu test in progress, Windows starting, macOS queued at latest check.
- Corrected-head bounded Fuzz run [50278063934](https://github.com/jilieryuyi/go-headless/actions/runs/50278063934): workflow in progress; relative-selector fuzz step pending.

- Follow-up run [50278063896](https://github.com/jilieryuyi/go-headless/actions/runs/50278063896) showed the two literals still retained an accidental trailing backslash before the closing raw-string delimiter; both cases parsed as invalid selectors. Corrected the closing delimiters in test commit `5335bf0f1d8de33ee45318d79eb1fce57ea39850`.
- New exact-head Go run [50278222915](https://github.com/jilieryuyi/go-headless/actions/runs/50278222915) and bounded Fuzz run [50278222814](https://github.com/jilieryuyi/go-headless/actions/runs/50278222814) are queued/in progress; acceptance pending.


## Corrected-head validation update

- Go run [50278222915](https://github.com/jilieryuyi/go-headless/actions/runs/50278222915): Ubuntu and Windows `go test ./...` and `go vet ./...` passed; macOS remained queued at latest check.
- Fuzz run [50278222814](https://github.com/jilieryuyi/go-headless/actions/runs/50278222814): bounded relative-selector Fuzz step passed; later CSS fuzz steps were still running.
- Stage 203 remains open only for macOS and full workflow completion evidence; do not treat queued work as a pass.
