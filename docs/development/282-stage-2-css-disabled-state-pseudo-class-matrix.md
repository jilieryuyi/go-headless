# Stage 282 — Disabled-state pseudo-class interaction matrix

## Goal

Audit and lock down the supported `:enabled` / `:disabled` behavior across form controls, disabled fieldsets, the first-legend exception, and select/optgroup/option inheritance. Keep this increment narrowly scoped to static HTML state matching.

## Plan and progress

- [x] Inspect the current `:enabled` / `:disabled` branch in `matchesCSSStructuralPseudo`.
- [x] Confirm disabledness resolution uses direct attributes, fieldset inheritance for button/input/select/textarea, and nearest-select/optgroup inheritance for option/optgroup.
- [ ] Add a dedicated colocated regression file, `css_disabled_state_test.go`, for enabled/disabled state matrix coverage.
- [ ] Cover direct disabled controls and controls disabled by an ancestor fieldset.
- [ ] Cover first-legend exemption, later legends, nested fieldsets, and controls within contenteditable containers.
- [ ] Cover select, optgroup, and option inheritance, including select disabled by fieldset and select inside first legend.
- [ ] Verify focused/full CGO-disabled tests, vet, and exact-head CI on Linux, macOS, and Windows.

## Scope notes

Do not infer dynamic form state, user interaction, or browser layout. The target is selector matching against the parsed static DOM. Preserve existing HTML disabledness boundaries; do not propagate disabledness to unrelated elements or siblings.

## Status

- Plan recorded; regression tests pending.
