# Stage 369 — HTML namespace boundaries for disabled fieldset and datalist ancestry

## Goal

Ensure HTML disabled-fieldset inheritance and datalist constraint-validation barring only recognize actual HTML namespace ancestors. Foreign SVG / MathML elements named `fieldset` or `datalist` must not affect HTML controls nested at HTML integration points.

## Planned changes

- Restrict `isCSSDisabledByFieldset` ancestor discovery and first-legend handling to HTML namespace elements.
- Restrict `isCSSInsideDatalist` to HTML namespace datalist ancestors.
- Add colocated tests for HTML controls under foreign SVG / MathML lookalikes and positive controls for genuine HTML ancestors.

## Progress

- [x] Inspect fieldset disabled inheritance, first-legend exception, datalist candidate barring, and existing colocated tests.
- [x] Identify ancestor traversal that currently checks local tag names without namespace validation.
- [x] Add HTML namespace checks to disabled-fieldset discovery, first-legend handling, and datalist ancestor discovery in `css.go` (`813b60f`).
- [x] Add foreign SVG / MathML fieldset regressions and HTML fieldset controls in `css_disabled_state_test.go` (`44a9411`).
- [x] Add foreign SVG / MathML datalist regressions and HTML datalist controls in `css_validity_container_test.go` (`7c9e153`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Exact-head CI has not yet been associated with latest implementation/test head `7c9e153`; earlier runs `50326939999` / `50327298435` covered earlier code/test commits and exposed fixture issues that were corrected. CI does not block Stage 370.
- [x] Update plan, roadmap, and this record with exact commits; validation remains pending.

## Status

## Commits

- Implementation: `813b60f58379738d2a319ee3cac9918cd3017cc2`.
- Fieldset regression tests: `44a9411a3b160acd88f7c964f7c9a56782b4c2dd`.
- Datalist regression tests: `7c9e153dfb825376d9f3c5f1a2f74129de29daf1`.

## Validation

- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows both passed `go test ./...` and `go vet ./...`; macOS remains queued. Local Go tests/vet are unavailable in this execution environment.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI PENDING.
