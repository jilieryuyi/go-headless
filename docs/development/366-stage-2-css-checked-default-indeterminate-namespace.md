# Stage 366 — HTML namespace applicability for checked/default/indeterminate pseudo-classes

## Goal

Ensure `:checked`, `:default`, and `:indeterminate` only interpret HTML form controls and progress elements as such. Foreign SVG / MathML elements with matching local tag names must not inherit HTML pseudo-class behavior, while real HTML elements at integration points remain supported.

## Planned changes

- Add an HTML-namespace applicability guard for the three pseudo-classes in the CSS structural pseudo matcher.
- Add colocated regression tests for SVG / MathML tag-name lookalikes and HTML elements inside `foreignObject` / `annotation-xml encoding="text/html"`.
- Keep all tests in `css_default_state_test.go`; no separate test directory.

## Progress

- [x] Inspect `css.go` checked/default/indeterminate matching and `css_default_state_test.go`.
- [x] Confirm the current branches dispatch by local tag name without an HTML namespace check.
- [x] Add the namespace guard in `css.go` and colocated regression coverage in `css_default_state_test.go`.
- [x] Commit tests `dd5256225fc2de717d4f50fe566df46ff58fa6e5` and implementation `076d6ba716a17e57fd9686050b7a91f91e3f193e`.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 367.
- [x] Update the plan, roadmap, and this record with exact commits.
- [ ] Record exact-head CI results when available.

## Status

## Commits

- Regression tests: `dd5256225fc2de717d4f50fe566df46ff58fa6e5`.
- Implementation: `076d6ba716a17e57fd9686050b7a91f91e3f193e`.
- Corrected MathML fixture to use non-integration-point `<mrow>` rather than `<mi>`: `8bacd879104309b40680681e4c90bf2f51c16116`.
- Removed the invalid expectation that a submit button nested under SVG `foreignObject` is necessarily associated with the surrounding form; default-submitter form-owner semantics remain covered by the dedicated tests (`8d6e3d4`).

## Validation

- Initial combined CI exposed the `<mi>` text-integration-point fixture issue; the foreign radio now resides in `<mrow>`.
- Run [50327298435](https://github.com/jilieryuyi/go-headless/actions/runs/50327298435) exposed an invalid `foreignObject` default-submitter expectation, removed in `8d6e3d4`.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows both passed `go test ./...` and `go vet ./...`; macOS remains queued.
- Keep the stage open until exact-head cross-platform checks complete.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TEST COMMITTED; EXACT-HEAD VALIDATION PENDING.
