# Stage 290 — Read-only/read-write editability boundaries

## Goal

Verify CSS UI `:read-only` and `:read-write` matching for input/textarea controls and contenteditable editing hosts/descendants. Cover readonly applicability by input type, disabled and disabled-fieldset inheritance, and contenteditable state inheritance.

## Plan and progress

- [x] Audit `matchesCSSStructuralPseudo`, `isCSSInputReadonlyApplicable`, and `isCSSContentEditable`.
- [x] Confirm no dedicated `:read-only` / `:read-write` regression matrix currently exists.
- [ ] Add input-type matrix for readonly applicability, including missing/empty/unknown fallback and non-applicable types.
- [ ] Cover textarea readonly, disabled controls, and disabled-fieldset first-legend exception.
- [ ] Cover contenteditable true/false/plaintext-only, invalid-value inheritance, and nested override behavior.
- [ ] Verify non-editable elements and select controls do not incorrectly match `:read-write`.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope

Static parsed markup. Runtime editing state, designMode, and script-driven contenteditable mutations are out of scope.

## Status

- Plan recorded; regression tests pending.
