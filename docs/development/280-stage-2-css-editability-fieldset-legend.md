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

## Progress update

- [x] Added `css_editability_test.go` coverage for input and textarea descendants of a disabled fieldset.
- [x] Verified first legend descendants remain `:read-write` and do not match `:read-only`.
- [x] Verified controls outside the first legend, inside later legends, and inside nested fieldsets are `:read-only`.
- [x] Verified a nested disabled fieldset still disables its own first-legend control despite the outer first-legend exception.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Test commit: [1bc1777bb8f544737745664e5b9c6aa13cb80b52](https://github.com/jilieryuyi/go-headless/commit/1bc1777bb8f544737745664e5b9c6aa13cb80b52).

## CI update

- [x] Exact-head run [50306609483](https://github.com/jilieryuyi/go-headless/actions/runs/50306609483): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remained queued at last check.
