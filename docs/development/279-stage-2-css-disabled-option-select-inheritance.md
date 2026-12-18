# Stage 279 — `:disabled` inheritance for options and optgroups

## Goal

Implement the HTML definition of actually disabled options and optgroups: they are disabled when their nearest ancestor `select` is disabled, even when the select itself is disabled through a disabled fieldset. Preserve direct `disabled` attributes on options and optgroups.

## Plan and progress

- [x] Audit found the current matcher checks an option's own `disabled` attribute and its parent optgroup, but not a disabled ancestor select. It also does not account for a disabled select when matching an optgroup.
- [ ] Resolve nearest ancestor select disabledness for option and optgroup.
- [ ] Include fieldset-derived disabledness of the select.
- [ ] Add colocated regression tests.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — disabled elements](https://html.spec.whatwg.org/multipage/semantics-other.html#disabled-elements).

## Status

- Plan recorded; implementation pending.
