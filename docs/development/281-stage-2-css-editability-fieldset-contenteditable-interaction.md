# Stage 281 — Editability boundaries inside disabled fieldsets

## Goal

Close the Stage 280 editability handoff by proving that disabled-fieldset inheritance applies to form controls without suppressing independent `contenteditable` editing. Also prove that contenteditable ancestry does not override readonly/disabled form-control state, including controls inside the first-legend exception.

## Plan and progress

- [x] Inspect `matchesCSSStructuralPseudo`, `isCSSContentEditable`, and `isCSSDisabledByFieldset` in `css.go`.
- [x] Confirm the implementation applies fieldset disabledness only to input/textarea controls; other elements use the contenteditable state chain.
- [ ] Add colocated regressions in `css_editability_test.go` for contenteditable roots and inherited descendants inside a disabled fieldset.
- [ ] Cover explicit `contenteditable=false` boundaries and nested `contenteditable=true` overrides.
- [ ] Verify that disabled-fieldset controls remain readonly inside a contenteditable subtree, and that a readonly control remains readonly even inside the first legend.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Implementation notes

The HTML disabled-fieldset rule affects listed form controls; it does not disable arbitrary editable content. The CSS editability matcher already separates form-control handling from contenteditable handling. This stage is intended to lock that distinction down with regressions rather than broaden behavior.

## Status

- Plan recorded; regression tests pending.
