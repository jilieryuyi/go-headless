# Stage 269 — Contenteditable `:read-write` / `:read-only` boundaries

## Goal

Extend static editability matching beyond form controls to contenteditable elements, including inherited editing state and nested explicit boundaries.

## Plan and progress

- [x] Audit the current matcher; input/textarea state is covered, contenteditable inheritance is not.
- [ ] Resolve empty/true/plaintext-only as editable and false as a boundary.
- [ ] Let invalid contenteditable values inherit from the nearest ancestor with a valid value.
- [ ] Preserve input/textarea readonly and disabled behavior.
- [ ] Add colocated tests in `css_editability_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Added `isCSSContentEditable` with nearest-valid-ancestor resolution.
- [x] Treat empty/true/plaintext-only as editable, false as a boundary, and invalid values as inherited.
- [x] Preserve input/textarea readonly and disabled state rather than overriding it from a contenteditable ancestor.
- [x] Added colocated tests in `css_editability_test.go` for inheritance, nested overrides, invalid values, and form controls.
- [x] Exact-head Actions run [50302562962](https://github.com/jilieryuyi/go-headless/actions/runs/50302562962): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remains queued at last check.

Implementation commit: [5c1d9172de00ab4d006e3a0b98d6aafeecebded6](https://github.com/jilieryuyi/go-headless/commit/5c1d9172de00ab4d006e3a0b98d6aafeecebded6).
Test commit: [1945b7db98ee06c7d94219d041d796581a4e705e](https://github.com/jilieryuyi/go-headless/commit/1945b7db98ee06c7d94219d041d796581a4e705e).
