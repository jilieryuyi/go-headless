# Stage 721 — CSS :dir() HTML input directionality state conformance

**Status: PLAN ARCHIVED — implementation in progress**

## Context

A standards audit of Stage 720 against the current WHATWG HTML directionality algorithm found two gaps in `cssResolvedDirection` / `cssFirstStrongDirection`:

1. The auto-directionality form-associated input states include Hidden, Text, Search, Telephone, URL, Email, Password, Submit Button, Reset Button, and Button. Stage 720 incorrectly forced several of these states to LTR.
2. An input in the Telephone state has LTR directionality when its `dir` state is Undefined (missing or invalid), even when its parent is RTL.

Reference: [WHATWG HTML — The dir attribute](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute).

## Scope and acceptance criteria

- [ ] Use the spec-defined auto-directionality input state set: hidden, text, search, tel, url, email, password, submit, reset, button (and invalid/missing type defaults to text).
- [ ] Keep checkbox, radio, file, image, number, range, color, date/time states out of value-based auto directionality.
- [ ] Resolve `input[type=tel]` to LTR when its `dir` state is missing or invalid, independent of an RTL ancestor.
- [ ] Preserve explicit `dir=ltr`, `dir=rtl`, and `dir=auto` handling for telephone inputs.
- [ ] Add colocated `:dir()` tests in root `css_test.go`, including functional selector integration where useful.
- [ ] Run exact-head Go Test/Vet on Ubuntu, macOS, and Windows; track CSS fuzz independently.

## Implementation plan

1. Correct the auto-directionality input-state allowlist in `cssFirstStrongDirection`.
2. Apply the Telephone-state LTR exception in `cssResolvedDirection` only after explicit valid `dir` handling.
3. Add RTL-parent fixtures for automatic-value states and missing/invalid-dir telephone controls.
4. Keep all CSS regressions in root `css_test.go`.
5. Update the master plan, roadmap, and this record with commits and CI evidence.

## Progress

- [x] Audited Stage 720 against the current WHATWG directionality algorithm.
- [x] Archived this plan before implementation.
- [ ] Correct input-state handling.
- [ ] Add colocated regression tests.
- [ ] Verify exact-head CI and fuzz independently.

CI failures or delays do not block unrelated development increments.
