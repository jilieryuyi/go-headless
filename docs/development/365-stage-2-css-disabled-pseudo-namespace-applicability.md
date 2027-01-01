# Stage 365 — HTML namespace applicability for disabled-state pseudo-classes

## Goal

Ensure `:enabled` and `:disabled` apply only to HTML form-associated elements, not foreign-namespace SVG or MathML elements that happen to use the same local tag names. Preserve HTML behavior at SVG `foreignObject` and MathML `annotation-xml encoding="text/html"` integration points.

## Planned changes

- Add namespace guards to disabled-state pseudo-class matching, the shared HTML form-control predicate used by validity aggregation, and required/optional applicability.
- Add regression coverage for foreign SVG / MathML controls and HTML controls parsed at HTML integration points.
- Keep the regression beside the CSS disabled-state implementation tests in `css_disabled_state_test.go`.
- Avoid changing unrelated CSS pseudo-class behavior.

## Progress

- [x] Refresh `main`, inspect `css.go`, `css_disabled_state_test.go`, plan, roadmap, and current Actions status.
- [x] Identify that disabled-state matching currently switches on local tag name without checking HTML namespace.
- [x] Add the narrow namespace guard and colocated regression test in `css.go` and `css_disabled_state_test.go`.
- [x] Commit implementation `0a991e2e2f5a69277eab7f91120f4dbbaf91712c` and regression test `1ee7b991954928ff74c356203945c9382b1dadff`.
- [x] Extend regression coverage to foreign required/validity pseudo-classes and guard `:required` / `:optional` in the HTML namespace (`e2eb281`, `a8e6a77`).
- [x] Correct MathML fixture placement: `<mi>` is a text integration point, so foreign lookalike controls now use `<mrow>` (`621a1ec`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [x] Initial implementation head `0a991e2` passed test and vet on Ubuntu and Windows in run [50325921603](https://github.com/jilieryuyi/go-headless/actions/runs/50325921603); macOS remains queued.
- [ ] Validate final expanded head `a8e6a77` on Ubuntu, Windows, and macOS; no exact-head run is currently associated. CI does not block Stage 366.
- [x] Update plan, roadmap, and this record with exact commits.
- [x] Record the initial partial CI result; final exact-head validation remains pending.

## Status

## Commits

- Initial implementation: `0a991e2e2f5a69277eab7f91120f4dbbaf91712c`.
- Initial regression test: `1ee7b991954928ff74c356203945c9382b1dadff`.
- Expanded foreign required/validity coverage: `e2eb28133a436036c84bfc56e02ad7d82c7d7379`.
- Required/optional namespace guard: `a8e6a77d15cd32bd6516c1ac67fdd49e22bfb0fa`.
- Helper documentation commit: `a9251d77b53732404ab725c2a5d235a3067b1ac7`.

## Validation

- Run [50325921603](https://github.com/jilieryuyi/go-headless/actions/runs/50325921603) checked out `0a991e2e2f5a69277eab7f91120f4dbbaf91712c`; Ubuntu and Windows test/vet passed, macOS remains queued. This run predates the expanded test and required/optional guard.
- Initial combined CI for later namespace tests exposed that `input` inside MathML `<mi>` is parsed as HTML at a text integration point, not as a foreign MathML node. The Stage 365 fixture now uses `<mrow>` in commit `621a1ecd8677306e8cb5f24176c46318651ff958`.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows both passed `go test ./...` and `go vet ./...`; macOS remains queued.

## Status

IMPLEMENTATION AND EXPANDED COLOCATED REGRESSION TESTS COMMITTED; FINAL EXACT-HEAD VALIDATION PENDING.
