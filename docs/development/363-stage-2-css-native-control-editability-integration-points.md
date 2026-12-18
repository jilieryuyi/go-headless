# Stage 363 — Native form-control editability at foreign-content HTML integration points

## Goal

Ensure native HTML input and textarea editability rules remain authoritative when those controls are parsed inside SVG and MathML HTML integration points.

## Findings and changes

- Added `TestCSSNativeControlEditabilityAtForeignContentHTMLIntegrationPoints` to `css_editability_test.go`.
- Covered editable, readonly, and disabled input/textarea elements inside SVG `foreignObject` and MathML `annotation-xml encoding="text/html"`.
- Verified local and outer HTML `contenteditable` ancestors do not override native input/textarea readonly and disabled rules.
- No production defect was demonstrated; this stage changes tests only.

## Plan and progress

- [x] Refresh main, roadmap, implementation, related tests, and Actions.
- [x] Audit HTML input/textarea namespace and editability at SVG and MathML integration points.
- [x] Add focused colocated regression coverage in `css_editability_test.go`.
- [x] Verify editable, readonly, and disabled native controls at both integration points.
- [x] Verify outer and local contenteditable hosts do not override native control editability.
- [x] Update the development plan, roadmap, and stage record.
- [ ] Local Go tests/vet unavailable in this session; exact-head GitHub Actions pending.

## Validation

- Local `go test ./...` and `go vet ./...` were not run because no checked-out Go workspace is available in this session.
- Exact-head run [50324928876](https://github.com/jilieryuyi/go-headless/actions/runs/50324928876): Ubuntu fails in the same 10 disabled-state / constraint-validity tests; neither the Stage 362 integration-point test nor this Stage 363 native-control test appears in the failure list. Windows is still in progress and macOS queued. CI remains non-blocking.

## Status

REGRESSION TESTS COMMITTED; UBUNTU RUN SHOWS NO FAILURES IN STAGE 362/363 EDITABILITY TESTS, BUT FULL SUITE FAILS IN 10 OTHER TESTS; WINDOWS/MACOS PENDING.
