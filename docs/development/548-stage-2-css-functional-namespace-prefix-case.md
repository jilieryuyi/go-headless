# Stage 548 — Case-sensitive namespace prefixes in functional selector arguments

## Goal
Verify exact-case namespace prefix lookup remains intact when namespace-qualified type and attribute selectors are nested inside functional pseudo-classes.

## Scope
- Exercise case-distinct prefixes inside `:is()` and `:where()` selector lists.
- Exercise case-distinct namespace-qualified attribute selectors inside `:not()`.
- Verify namespace context propagation does not normalize prefix case or accidentally use another prefix binding.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Reviewed existing namespace propagation coverage through `:is()`, `:where()`, and `:not()`.
- [x] Added `:is(SVG|rect)` and `:where(svg|rect)` cases for independent case-distinct prefix bindings.
- [x] Added `:not([SVG|href])` and `:not([svg|href])` cases to verify exact-case attribute lookup.
- [x] No production-code defect demonstrated; namespace context propagation retains exact-case lookup.

## Acceptance
- Nested selectors resolve exact-case namespace prefixes to their declared URI.
- Case-distinct prefixes remain independent inside functional pseudo-classes.
- Existing forgiving/unforgiving selector-list behavior remains unchanged.

- [x] Exact-head Go run [4733](https://github.com/jilieryuyi/go-headless/actions/runs/50446206126) was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run [786](https://github.com/jilieryuyi/go-headless/actions/runs/50446206154) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block the next stage.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI source correction
The appended test initially contained escaped raw-string delimiter characters due to the repository write payload. The delimiter was corrected immediately in a follow-up commit before validation.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
