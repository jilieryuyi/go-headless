# Stage 210 — Escaped pseudo-class names in nested :has() detection

## Goal

Ensure the prohibition on nested `:has()` is enforced after CSS identifier escape decoding. The current lexical pre-scan skips escapes but does not decode escaped pseudo-class names, while the normalizer later decodes them.

## Plan and progress

- [x] Inspect `containsCSSHasPseudo` and `normalizeCSSCompound`.
- [x] Identify a bypass: an escaped spelling such as `:\\68 as(...)` can decode to `:has(...)` after the pre-scan has skipped the escaped character.
- [x] Add root `css_test.go` regressions proving nested escaped `:has()` is rejected.
- [x] Add positive controls for escaped identifier text and attribute-string contents that merely resemble `:has(`.
- [x] Fix nested detection by comparing decoded pseudo-class identifiers without treating escaped punctuation or strings as syntax.
- [ ] Verify full tests/vet, cross-platform CI, and bounded selector Fuzz.

## Constraints

- Keep CSS tests in root `css_test.go`.
- Keep the production fix scoped to nested-`:has()` detection.
- Update this record, global plan, and roadmap.
- CI failures or queue delays must not stop further development.


## Implementation update

- Added `TestCSSHasRejectsEscapedNestedPseudoClassNames` in root `css_test.go`.
- Confirms escaped lowercase and uppercase spellings of `:has()` cannot bypass the nested-`:has()` restriction, including per-character hex escapes and six-digit hex escapes with terminator whitespace.
- Positive controls confirm an escaped class identifier and attribute-string text containing `:has(...)` remain valid.
- Updated `containsCSSHasPseudo` to consume CSS escapes in pseudo-class identifiers, decode the identifier, and compare its ASCII-lowercased value to `has`.
- Test commit: `554d47774f376a85145f1dcb03f8b3721a34e7c8`.
- Production fix commit: `ab9fae59d6316d69ef37c1ecc13cfcac6d26ed60`.
- Go run [50280278103](https://github.com/jilieryuyi/go-headless/actions/runs/50280278103): Ubuntu and Windows tests/vet passed; macOS remains queued. This run predates the additional escape variants in test commit `954b23b01b04e26c6782c5a2d5c4486ef0e4b3e4`.
- Fuzz run [50280278263](https://github.com/jilieryuyi/go-headless/actions/runs/50280278263) completed successfully; all four bounded fuzz steps passed.
- Earlier Go run [50280249785](https://github.com/jilieryuyi/go-headless/actions/runs/50280249785) and Fuzz run [50280249730](https://github.com/jilieryuyi/go-headless/actions/runs/50280249730) were triggered by the test commit before the production fix; do not use them as exact-fix validation.


- Additional test expansion commit: `954b23b01b04e26c6782c5a2d5c4486ef0e4b3e4`.
- The expanded test commit was pushed after the initial exact-fix CI runs; it requires its own exact-head validation. Workflow lookup had not yet returned runs for this commit.
