# Stage 280 — `:read-write` fieldset inheritance and first-legend exception

## Goal

Ensure CSS editability pseudo-classes reflect disabled-fieldset inheritance. A form control inside a disabled fieldset is not mutable and matches `:read-only`, except when it is inside the fieldset's first legend element. A later legend is not exempt. Nested fieldsets must respect the nearest applicable disabled-fieldset rules.

## Plan and progress

- [x] Audit confirms `:read-write` delegates fieldset disabledness to `isCSSDisabledByFieldset`; existing editability tests do not explicitly cover first-legend exception behavior.
- [ ] Add input and textarea regression cases in the first legend and outside it.
- [ ] Add later-legend and nested-fieldset cases.
- [ ] Preserve contenteditable and readonly input-type boundaries.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — disabled elements and fieldset descendants](https://html.spec.whatwg.org/multipage/semantics-other.html#disabled-elements).

## Status

- Plan recorded; tests pending.
