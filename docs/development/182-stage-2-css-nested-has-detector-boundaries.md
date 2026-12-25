# Stage 182 — CSS nested :has() detector boundaries

## Goal

Make `containsCSSHasPseudo` reliably distinguish nested functional pseudo-classes from text inside attribute selectors, comments, and escaped CSS identifiers.

## Audit findings

- The helper used a bracket-depth counter and skipped only one byte after a backslash instead of consuming a complete CSS escape.
- It did not skip CSS comments, so a comment containing literal `:has(` could be reported as a nested pseudo-class when the helper is called directly.
- The scanner did not preserve delimiter type/order when deciding whether a colon occurred inside an attribute selector.
- Production stylesheet parsing strips comments before selector normalization, but the helper should still have a well-defined lexical contract and be safe for direct reuse/tests.

## Plan

1. Consume CSS escapes with `consumeCSSEscape`, rejecting malformed escape sequences conservatively.
2. Skip complete CSS comments.
3. Track `()`, `[]`, and `{}` with a typed delimiter stack; only matching closers pop.
4. Treat quoted text inside an open attribute selector as opaque.
5. Detect `:has(` only outside attribute selector contents.
6. Add colocated helper tests for comments, escaped colons, quoted attribute values, and nested functional pseudo-classes.
7. Verify exact-head Go tests/vet and CSS Fuzz; CI does not gate the next development increment.

## Progress

- [x] Audit `containsCSSHasPseudo` escape, comment, and delimiter handling.
- [x] Replace bracket counter with a typed delimiter stack.
- [x] Consume complete CSS escapes and skip comments.
- [x] Preserve quoted attribute-selector contents.
- [x] Add direct regression tests in root `css_test.go`.
- [ ] Verify exact-head Go tests/vet and CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

The final test commit is `570f78767edc0d468c7bb4265778cbb89a4dd303`. A matching workflow run was not yet returned when this record was written. Prior Stage 180 rerun `50264342477` has Ubuntu and Windows Go jobs passing; macOS remains queued. Fuzz run `50264342500` remains in progress.


## CI snapshot and fixture correction

- Initial Go run `50264615039` failed because the escaped-colon fixture contained two CSS backslashes, representing an escaped backslash followed by a real pseudo-class colon. The intended test is one CSS escape before the colon.
- Corrected the fixture using a Go double-quoted string in commit `a4eaa3ab3d744852a291403533a07c63682a5e40`.
- Exact-head Go run [50264778996](https://github.com/jilieryuyi/go-headless/actions/runs/50264778996) and Fuzz run [50264779011](https://github.com/jilieryuyi/go-headless/actions/runs/50264779011) are queued.
- Stage 182 remains IN PROGRESS; no passing result is claimed.


## Latest verification snapshot

- Go run [50264778996](https://github.com/jilieryuyi/go-headless/actions/runs/50264778996): Ubuntu and Windows passed; macOS remains queued.
- CSS Fuzz run [50264779011](https://github.com/jilieryuyi/go-headless/actions/runs/50264779011) remains in progress.
- Stage remains open until macOS and Fuzz complete.
