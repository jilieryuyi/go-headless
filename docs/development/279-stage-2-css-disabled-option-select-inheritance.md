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

## Progress update

- [x] Added `isCSSDisabledBySelect`, which resolves the nearest ancestor select and includes disabled-fieldset inheritance on that select.
- [x] `option` now inherits disabledness from its nearest select and disabled parent optgroup; `optgroup` inherits disabledness from its nearest select.
- [x] Added colocated tests for directly disabled select, inherited option/optgroup, directly disabled optgroup/option, enabled select, and select disabled through fieldset.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [ff84c89ecf16279629323208001985a40bf8dd77](https://github.com/jilieryuyi/go-headless/commit/ff84c89ecf16279629323208001985a40bf8dd77).
Test commit: [fd5f0f6aa0764cd349f0f9b0e3b33d043c4ef278](https://github.com/jilieryuyi/go-headless/commit/fd5f0f6aa0764cd349f0f9b0e3b33d043c4ef278).

## CI update

- [ ] Implementation push run [50306375217](https://github.com/jilieryuyi/go-headless/actions/runs/50306375217) and follow-up test push run [50306397842](https://github.com/jilieryuyi/go-headless/actions/runs/50306397842) were queued at last check; validation is pending.

## CI update

- [x] Exact-head run [50306397842](https://github.com/jilieryuyi/go-headless/actions/runs/50306397842): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remained queued at last check.
