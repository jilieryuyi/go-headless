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
- Exact-head GitHub Actions will be checked independently; CI remains non-blocking.

## Status

REGRESSION TESTS COMMITTED; VALIDATION PENDING.
