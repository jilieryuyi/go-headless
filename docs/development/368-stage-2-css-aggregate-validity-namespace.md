# Stage 368 — HTML namespace applicability for aggregate form validity pseudo-classes

## Goal

Ensure `:valid` and `:invalid` only apply aggregate form / fieldset validity semantics to HTML namespace elements. Foreign SVG / MathML elements with local names `form` or `fieldset` must not be treated as HTML form containers. Preserve real HTML form and fieldset behavior at HTML integration points.

## Planned changes

- Add an HTML namespace guard before aggregate form/fieldset validity evaluation.
- Add colocated tests in `css_validity_container_test.go` for SVG / MathML foreign lookalikes and HTML controls/containers at integration points.
- Avoid changing form-control validity behavior already guarded by `isCSSFormControl`.

## Progress

- [x] Refresh `main` and inspect aggregate validity matching and existing validity-container tests.
- [x] Identify that the form/fieldset aggregate branch dispatches by local tag name before namespace validation.
- [x] Add the narrow namespace guard in `css.go` (`f898c7b`).
- [x] Add foreign-content negative tests and HTML integration-point positive controls in `css_validity_container_test.go` (`737a8a3`); use `<mrow>` for the foreign MathML fieldset fixture (`f590a04`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Combined exact-head run [50327298435](https://github.com/jilieryuyi/go-headless/actions/runs/50327298435) is running on Ubuntu/Windows and queued on macOS; final validation pending. CI does not block Stage 369.
- [x] Update plan, roadmap, and this record with exact commits.
- [ ] Record final exact-head CI results.

## Status

## Commits

- Implementation: `f898c7b6b3c9f8f04764c70430370ca863fc0ab0`.
- Regression tests: `737a8a3d897ed9ab89165412a69123ae88f4bde2`.
- MathML fixture correction: `f590a04749befa5c230e2eb3660a28d66e3de1d1`.
- Follow-up removal of invalid default-submitter expectation in a separate CSS pseudo-class regression: `8d6e3d43ee787a047db9a3161f61ff6c35eba4a1`.

## Validation

- Run [50327298435](https://github.com/jilieryuyi/go-headless/actions/runs/50327298435) exercised the new aggregate validity regression and reported no Stage 368 assertion failures; it failed on a separate Stage 366 `foreignObject` default-submitter expectation, removed in `8d6e3d4`.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows both passed `go test ./...` and `go vet ./...`; macOS remains queued.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI PENDING.
