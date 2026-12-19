# Stage 721 — CSS :dir() HTML input directionality state conformance

**Status: IMPLEMENTED — exact-head verification pending**

## Context

A standards audit of Stage 720 against the current WHATWG HTML directionality algorithm found two gaps in `cssResolvedDirection` / `cssFirstStrongDirection`:

1. The auto-directionality form-associated input states include Hidden, Text, Search, Telephone, URL, Email, Password, Submit Button, Reset Button, and Button. Stage 720 incorrectly forced several of these states to LTR.
2. An input in the Telephone state has LTR directionality when its `dir` state is Undefined (missing or invalid), even when its parent is RTL.

Reference: [WHATWG HTML — The dir attribute](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute).

## Scope and acceptance criteria

- [x] Use the spec-defined auto-directionality input state set: hidden, text, search, tel, url, email, password, submit, reset, button; preserve invalid/missing type fallback to Text.
- [x] Keep checkbox, radio, file, image, number, range, color, date/time states out of value-based auto directionality.
- [x] Resolve `input[type=tel]` to LTR when its `dir` state is missing or invalid, independent of an RTL ancestor.
- [x] Preserve explicit `dir=ltr`, `dir=rtl`, and `dir=auto` handling for telephone inputs.
- [x] Add colocated `:dir()` tests in root `css_test.go` for auto-direction states, excluded states, and telephone inheritance exceptions.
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
- [x] Correct input-state handling in `css.go` (commit `c141ba903633e99ec0f6c879d39298559b819d5c`).
- [x] Add colocated regression tests in `css_test.go` (commits `ae0ecc6836a5686a3ec83c80e42094b902378761`, `3f2f8f0799dc6de9c6ea967610ab39938f36982f`, `732d2129e39f25d068df550794cddda423cb9de2`).
- [ ] Verify exact-head CI and fuzz independently.

CI failures or delays do not block unrelated development increments.


## Validation

- [ ] Exact-head Go Test/Vet on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz workflow.
- CI/fuzz remain independent validation tracks and do not block the next planned increment.


## CI failure and correction

- [x] Initial Go run [50488505463](https://github.com/jilieryuyi/go-headless/actions/runs/50488505463) exposed that the first allowlist rewrite accidentally made invalid input types LTR instead of applying the Text-state fallback. The failing cases were `auto-input-invalid-type` and `auto-input-invalid-spaced-type`.
- [x] Corrected the switch to explicitly exclude only non-auto states and let invalid/missing values use Text behavior: commit `d6fbc8f33b155a7cfb9be2426a8fb8c7b84cd618`.
- [x] Corrected-head Go Test/Vet run [50488613755](https://github.com/jilieryuyi/go-headless/actions/runs/50488613755) passed on Ubuntu, macOS, and Windows.


## Latest validation runs

- [ ] Corrected implementation Go Test/Vet run [50488613755](https://github.com/jilieryuyi/go-headless/actions/runs/50488613755) is in progress.
- [ ] CSS fuzz run [50488613788](https://github.com/jilieryuyi/go-headless/actions/runs/50488613788) remains in progress.
