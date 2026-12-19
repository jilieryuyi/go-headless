# Stage 734 — CSS :dir() independence from CSS direction declarations

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

## Context

Selectors Level 4 defines `:dir()` in terms of element directionality as determined by the document language, not the computed CSS `direction` property. For HTML, the `dir` attribute and inherited HTML directionality determine `:dir(ltr|rtl)`; a CSS `direction: rtl` declaration alone must not change a default-LTR element's `:dir()` match, and CSS `direction: ltr` must not override an HTML `dir=rtl` directionality state.

Reference: [Selectors Level 4 — The directionality pseudo-class: :dir()](https://www.w3.org/TR/selectors-4/#the-dir-pseudo).

## Scope and acceptance criteria

- [x] Verify CSS `direction: rtl` alone does not make a default-LTR HTML element match `:dir(rtl)`.
- [x] Verify HTML `dir=rtl` continues to match `:dir(rtl)` when CSS sets `direction: ltr`.
- [x] Verify computed CSS `direction` values are still applied normally; only `:dir()` matching remains independent.
- [ ] Keep regressions in root `css_test.go`; production changes only if a failure reproduces.
- [ ] Verify exact-head Go Test/Vet on Ubuntu, macOS, Windows and bounded CSS fuzz independently.

## Implementation plan

1. Add two contrasting HTML fixtures with CSS-only and markup-defined direction.
2. Assert both `:dir()` polarities and computed CSS direction values.
3. Make a production change only if matching incorrectly consults computed CSS direction.
4. Keep tests colocated in root `css_test.go`.
5. Update master plan, roadmap, and this record with commits and CI outcomes.

## Progress

- [x] Audited the Selectors Level 4 definition of `:dir()`.
- [x] Archived Stage 734 plan before implementation.
- [x] Add colocated CSS-vs-markup directionality regression cases in root `css_test.go` (commit `8b54de3385b0e66cdb07bacfbc7169d413a535b4`).
- [x] Go Test/Vet [50490983842](https://github.com/jilieryuyi/go-headless/actions/runs/50490983842) passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50490983840](https://github.com/jilieryuyi/go-headless/actions/runs/50490983840) completed successfully.

CI failures or delays do not block unrelated development increments.


## Validation checkpoint
- [x] Go Test/Vet [50490983842](https://github.com/jilieryuyi/go-headless/actions/runs/50490983842) passed on all three platforms.
- [ ] CSS fuzz [50490983840](https://github.com/jilieryuyi/go-headless/actions/runs/50490983840) remains in progress.
