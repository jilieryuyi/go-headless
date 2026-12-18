# Stage 367 — HTML namespace applicability for editability, placeholder, and range pseudo-classes

## Goal

Prevent foreign SVG / MathML elements with HTML form-control local names from inheriting native HTML `:read-write`, `:placeholder-shown`, `:in-range`, and `:out-of-range` behavior. Preserve the generic CSS UI read-only behavior for non-editable foreign elements and preserve real HTML controls at integration points.

## Planned changes

- Make native input/textarea editability handling namespace-aware without changing contenteditable semantics for ordinary elements.
- Restrict `:placeholder-shown` to HTML input/textarea elements.
- Require an HTML-namespace input for numeric range pseudo-class applicability.
- Add regressions beside the existing editability tests and constraint-validity/range tests; keep tests grouped with their modules.

## Progress

- [x] Refresh `main`, inspect current pseudo-class branches, helper predicates, and colocated tests.
- [x] Identify missing namespace guards in native editability, placeholder, and range matching.
- [x] Add namespace-aware native editability handling, `:placeholder-shown` applicability, and HTML-only numeric range applicability in `css.go` (`fbd82cb`).
- [x] Add SVG / MathML lookalike regressions and HTML integration-point positive controls in `css_editability_test.go` (`46ab939`) and new module-focused `css_input_state_test.go` (`3aa90a9`).
- [x] Correct MathML lookalike fixtures to use `<mrow>` because `<mi>` is an HTML text integration point (`834ec4a`, `da4ff79`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [x] Investigate run [50326939999](https://github.com/jilieryuyi/go-headless/actions/runs/50326939999): Ubuntu and Windows failed only on MathML cases incorrectly placed under `<mi>`; the same parser integration-point issue affected Stages 365/366.
- [x] Correct all affected MathML fixtures to use `<mrow>` (`621a1ec`, `8bacd87`, `834ec4a`, `da4ff79`, `f590a04`).
- [x] Remove the separate invalid default-submitter assertion found by the combined run (`8d6e3d4`); default form-owner behavior is already covered by dedicated cases.
- [x] Run [50327298435](https://github.com/jilieryuyi/go-headless/actions/runs/50327298435) passed the corrected MathML namespace cases on Ubuntu/Windows; it exposed one unrelated invalid `foreignObject` default-submitter assertion, removed in `8d6e3d4`.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows both passed `go test ./...` and `go vet ./...`; macOS remains queued.
- [x] Update plan, roadmap, and this record with exact commits; final validation remains pending.

## Status

## Commits

- Implementation: `fbd82cb00da011bb62d3682a312b9ca3b29ad08e`.
- Editability regressions: `46ab93972f2b0ba4ad6b93877ea130363f92b844`.
- Placeholder / range regressions: `3aa90a9169f33e38317906f7b2907d3687e02662`.
- MathML fixture corrections: `834ec4ad334e7727e6151e4e48eab9f8837094da`, `da4ff79e10ad422bf9a4ff5e6b6e71a192ecc7a7`.

## Validation

- Exact-head Go workflow [50326939999](https://github.com/jilieryuyi/go-headless/actions/runs/50326939999) is queued; no local Go workspace is available for focused tests or vet.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI PENDING.
