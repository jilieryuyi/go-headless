# Stage 178 — CSS declaration scanner delimiter pairing

## Goal

Make CSS declaration importance-suffix and declaration-colon scanners respect matching simple-block delimiters, so crossed closers cannot expose nested punctuation as top-level syntax.

## Audit findings

- `findCSSImportantSuffix` used independent parenthesis, square-bracket, and curly-brace counters.
- `findCSSDeclarationColon` used the same independent-counter strategy while correctly skipping comments and quoted strings.
- Crossed delimiter sequences can reduce independent counters to zero even though an outer block remains open. This can misclassify a nested `!important` marker or colon as declaration-level syntax.
- Earlier stages already migrated function-end, var fallback, and whitespace scanners to typed delimiter stacks. These two declaration scanners were the remaining adjacent paths identified in the Stage 178 audit.

## Plan

1. Replace independent counters in both scanners with typed delimiter stacks.
2. A closer only pops the innermost opener when its delimiter type matches.
3. Preserve escape handling, quoted-string handling, and comment skipping.
4. Add colocated `css_test.go` regressions for crossed delimiters and comment/quoted-colon behavior.
5. Run exact-head Go tests/vet and bounded CSS Fuzz; record platform outcomes independently and continue development regardless of queued/failed CI.

## Progress

- [x] Audit both declaration scanners and identify crossed-closer ambiguity.
- [x] Migrate `findCSSImportantSuffix` to typed delimiter stack.
- [x] Migrate `findCSSDeclarationColon` to typed delimiter stack.
- [x] Add crossed-delimiter regressions in root `css_test.go`.
- [x] Retain comment and quoted-colon regression coverage.
- [ ] Verify exact code/test head with Go tests/vet and bounded CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending CI for exact code/test head `833571c0913903d9b59776f7c811db227b00550a`.


## CI snapshot

- [x] Ubuntu Go test/vet job passed in [Go run 50263325173](https://github.com/jilieryuyi/go-headless/actions/runs/50263325173).
- [x] Windows Go test/vet job passed in the same run.
- [ ] macOS job remains queued.
- [ ] Bounded CSS Fuzz [run 50263324060](https://github.com/jilieryuyi/go-headless/actions/runs/50263324060) remains in progress.
- Stage 178 remains open pending macOS and Fuzz completion; later work continues independently.
