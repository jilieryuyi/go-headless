# Stage 735 — CSS `:dir(auto)` Unicode first-strong conformance coverage

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

## Context

Stages 727–729 expanded URL input handling and made first-strong subtree scanning iterative and depth-bounded. The scanner delegates character classification to `bidi.LookupRune`, but current directionality fixtures are concentrated on basic Latin and Hebrew samples. This stage adds direct conformance coverage for Arabic (AL), neutral-only prefixes, supplementary-plane strong characters, and neutral-only/empty strings. Production changes are intentionally out of scope unless a regression exposes a defect.

## Scope and acceptance criteria

- [x] Add table-driven unit coverage for `cssFirstStrongInText` in root `css_test.go` (test commit `578a7d6c30ec7ffb02f9469f2c25295a651b6f9d`).
- [x] Verify neutral punctuation and Arabic-Indic digits do not override the first strong character.
- [x] Verify Arabic AL, Hebrew R, and supplementary-plane Adlam R resolve RTL; Latin and supplementary-plane Deseret L resolve LTR.
- [x] Verify the first strong character wins when LTR and RTL scripts are mixed in either order.
- [x] Verify empty and neutral-only strings return no strong direction.
- [x] Keep tests colocated in root `css_test.go`; no production change was necessary.
- [x] Exact-test-commit Go Test/Vet [50490745434](https://github.com/jilieryuyi/go-headless/actions/runs/50490745434) passed.
- [x] CSS fuzz [50490745459](https://github.com/jilieryuyi/go-headless/actions/runs/50490745459) passed.
- [x] Later main-head Go run [50490749951](https://github.com/jilieryuyi/go-headless/actions/runs/50490749951) passed.

## Implementation plan

1. Archive this plan before adding tests.
2. Add a focused table-driven test for `cssFirstStrongInText`.
3. Run exact-head Go Test/Vet and bounded CSS fuzz; inspect prior Stage 729 fuzz status.
4. Update the master plan, roadmap, and this stage record.

## Progress

- [x] Stage plan archived before implementation.
- [x] Add Unicode bidi-class and first-strong ordering test cases in `css_test.go`.
- [x] Exact-test-commit Go Test/Vet and CSS fuzz both passed.
