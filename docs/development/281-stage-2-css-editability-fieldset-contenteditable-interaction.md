# Stage 281 — Editability boundaries inside disabled fieldsets

## Goal

Close the Stage 280 editability handoff by proving that disabled-fieldset inheritance applies to form controls without suppressing independent `contenteditable` editing. Also prove that contenteditable ancestry does not override readonly/disabled form-control state, including controls inside the first-legend exception.

## Plan and progress

- [x] Inspect `matchesCSSStructuralPseudo`, `isCSSContentEditable`, and `isCSSDisabledByFieldset` in `css.go`.
- [x] Confirm the implementation applies fieldset disabledness only to input/textarea controls; other elements use the contenteditable state chain.
- [x] Add colocated regressions in `css_editability_test.go` for contenteditable roots and inherited descendants inside a disabled fieldset.
- [x] Cover explicit `contenteditable=false` boundaries and nested `contenteditable=true` overrides.
- [x] Verify that disabled-fieldset controls remain readonly inside a contenteditable subtree, and that a readonly control remains readonly even inside the first legend.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Implementation notes

The HTML disabled-fieldset rule affects listed form controls; it does not disable arbitrary editable content. The CSS editability matcher already separates form-control handling from contenteditable handling. This stage is intended to lock that distinction down with regressions rather than broaden behavior.

## Status

- Regression tests committed; focused/full tests, vet, and exact-head cross-platform CI pending.

Test commit: [3c4d75271c261be80da37fedb6cbd2c9de16f4a7](https://github.com/jilieryuyi/go-headless/commit/3c4d75271c261be80da37fedb6cbd2c9de16f4a7).

## CI update

- [x] Exact test commit [3c4d75271c261be80da37fedb6cbd2c9de16f4a7](https://github.com/jilieryuyi/go-headless/commit/3c4d75271c261be80da37fedb6cbd2c9de16f4a7), run [50307417063](https://github.com/jilieryuyi/go-headless/actions/runs/50307417063): Ubuntu full tests and vet passed.
- [x] Windows full tests and vet passed in run [50307417063](https://github.com/jilieryuyi/go-headless/actions/runs/50307417063).
- [ ] macOS full tests and vet remain queued at last check.
