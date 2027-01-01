# Stage 642 — CSS form-state pseudo-classes through functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Extend end-to-end regression coverage for HTML form-state pseudo-classes when nested in forgiving and negating functional selector lists. Preserve matching semantics, specificity, serialization, and computed-style cascade behavior.

## Plan

- [x] Add `TestCSSFormStateFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover required/optional and enabled/disabled controls through `:is()`, `:where()`, and `:not()`.
- [x] Assert exact matching sets across required enabled, optional enabled, and disabled controls.
- [x] Assert functional-pseudo specificity and selector serialization round-trip.
- [x] Assert computed-style cascade for the functional selectors.
- [ ] Run focused CSS tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` on the implementation head.
- [ ] Inspect Go matrix and CSS fuzz Actions; record failures and continue the next increment without blocking.

## File placement

- `css_test.go` — CSS tests remain colocated in the repository root.
- `docs/development/642-stage-2-css-form-state-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — current progress.

## Implementation commit

- Test commit: `7acb1093917799ba04857f864678c3bff3ab6611`.
- No production change; this stage exercises existing HTML form-state matching through the functional selector engine.

## Validation

Exact-head Go and CSS fuzz CI pending.


## CI correction

- Initial test commit `7acb1093917799ba04857f864678c3bff3ab6611` failed Go tests on all platforms because disabled controls also match `:optional`; the `:where(:optional)` outline rule correctly applied to the disabled fixture.
- Corrected the disabled fixture expectation in `b7676ff3825ed355ada2879c5ee9d08bd9232545`.
- This is a test expectation correction, not a production selector defect. Corrected-head CI is pending.


## Corrected-head validation

- [x] Go tests and `go vet` passed on Ubuntu and macOS for cumulative corrected test commit `e60e810a49368a72ac79e58afadc64cb1d4e8a2f`.
- [x] Windows Go tests and `go vet` steps passed for the same commit; job cleanup was completing at the last check.
- [ ] CSS fuzz workflow for the corrected cumulative head remained in progress.


## Final validation checkpoint

- [x] Go tests and `go vet` passed on Ubuntu, macOS, and Windows on the corrected cumulative head (run `50461144084`, commit `e60e810a`).
- [x] All five bounded CSS fuzz steps passed for Stage 642 run `50460942625`.
