# Stage 286 — Placeholder-shown type fallback and value boundaries

## Goal

Extend existing `:placeholder-shown` coverage without duplicating the baseline tests from earlier stages. Lock down input-type fallback and applicability, attribute-presence semantics, whitespace values, and independence from readonly/disabled state.

## Plan and progress

- [x] Audit the existing `:placeholder-shown` matcher and `isCSSInputTextEntryType` helper.
- [x] Confirm baseline empty/filled input, textarea, absent placeholder, and unsupported checkbox/number coverage already exists.
- [ ] Add colocated boundary tests to `css_placeholder_test.go`.
- [ ] Verify empty and unrecognized input type values fall back to the text state.
- [ ] Verify date/time/number and other non-text-entry types do not match.
- [ ] Verify empty placeholder attribute presence and whitespace in input/textarea values.
- [ ] Verify readonly and disabled do not independently suppress `:placeholder-shown`.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope notes

Static parsed markup only. The tests do not attempt to model browser autofill, user editing, dirty-value flags, or script-mutated IDL values.

## Status

- Plan recorded; regression tests pending.
