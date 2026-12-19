# Stage 733 — CSS :dir() independence from HTML language metadata

**Status: PLAN ARCHIVED — regression tests in progress**

## Context

HTML directionality and language metadata are separate concepts. The `lang` attribute identifies language but does not itself set text directionality. Directionality is determined by the HTML `dir` state, inheritance, and `dir=auto` first-strong processing. This stage locks down the distinction for CSS `:dir()` matching.

Reference: [WHATWG HTML — The dir attribute](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute) and [Selectors Level 4 — :dir()](https://www.w3.org/TR/selectors-4/#the-dir-pseudo).

## Scope and acceptance criteria

- [ ] Verify `lang=ar` alone does not make a default-LTR HTML element match `:dir(rtl)`.
- [ ] Verify `lang=en` does not override explicit `dir=rtl`.
- [ ] Verify `dir=auto` continues to use first-strong text regardless of `lang`.
- [ ] Verify `:lang()` and `:dir()` can match independently on the same element.
- [ ] Keep regression tests in root `css_test.go`; production changes only if a failure is reproduced.
- [ ] Verify exact-head Go Test/Vet and bounded CSS fuzz independently.

## Implementation plan

1. Add contrasting language-only, explicit-dir, and auto-dir fixtures.
2. Assert `:dir()` and `:lang()` outcomes independently and in compound selectors.
3. Make a production change only if a regression demonstrates incorrect coupling.
4. Keep tests colocated in root `css_test.go`.
5. Update master plan, roadmap, and this record with exact commits and CI results.

## Progress

- [x] Audited HTML language and directionality as separate attributes/algorithms.
- [x] Archived Stage 733 plan before implementation.
- [x] Add colocated `:lang()` / `:dir()` independence regressions in root `css_test.go` (commit `2ba1bfecd125ff2b7185bac56e281395bd25baba`).
- [ ] Record exact-head CI and fuzz outcomes.

CI failures or delays do not block unrelated development increments.
