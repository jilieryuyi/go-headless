# Stage 282 — Disabled-state pseudo-class interaction matrix

## Goal

Audit and lock down the supported `:enabled` / `:disabled` behavior across form controls, disabled fieldsets, the first-legend exception, and select/optgroup/option inheritance. Keep this increment narrowly scoped to static HTML state matching.

## Plan and progress

- [x] Inspect the current `:enabled` / `:disabled` branch in `matchesCSSStructuralPseudo`.
- [x] Confirm disabledness resolution uses direct attributes, fieldset inheritance for button/input/select/textarea, and nearest-select/optgroup inheritance for option/optgroup.
- [x] Add a dedicated colocated regression file, `css_disabled_state_test.go`, for enabled/disabled state matrix coverage.
- [x] Cover direct disabled controls and controls disabled by an ancestor fieldset.
- [x] Cover first-legend exemption, nested fieldsets, and controls within contenteditable containers.
- [x] Cover select, optgroup, and option inheritance, including select disabled by fieldset and select inside first legend.
- [ ] Verify focused/full CGO-disabled tests, vet, and exact-head CI on Linux, macOS, and Windows.

## Scope notes

Do not infer dynamic form state, user interaction, or browser layout. The target is selector matching against the parsed static DOM. Preserve existing HTML disabledness boundaries; do not propagate disabledness to unrelated elements or siblings.

## Status

- Regression matrix committed; CI validation pending.

Test commit: [9d3e0810a8fce2d521d16c702ffca0341b21fbb1](https://github.com/jilieryuyi/go-headless/commit/9d3e0810a8fce2d521d16c702ffca0341b21fbb1).

## CI update

- [x] Exact test commit [9d3e0810a8fce2d521d16c702ffca0341b21fbb1](https://github.com/jilieryuyi/go-headless/commit/9d3e0810a8fce2d521d16c702ffca0341b21fbb1), run [50307790406](https://github.com/jilieryuyi/go-headless/actions/runs/50307790406): Windows full tests and vet passed.
- [x] Ubuntu full tests and vet passed in run [50307790406](https://github.com/jilieryuyi/go-headless/actions/runs/50307790406).
- [ ] macOS full tests and vet remain queued at last check.
