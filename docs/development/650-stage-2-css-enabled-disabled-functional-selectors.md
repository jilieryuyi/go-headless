# Stage 650 — Enabled and disabled controls through functional selectors

**Status: COMPLETE**

## Goal

Extend functional-selector coverage for `:enabled` and `:disabled` across HTML form-associated controls. Verify disabled-fieldset inheritance and first-legend exceptions, disabled optgroups, and the distinction between a disabled select and its options.

## Plan

- [x] Add `TestCSSEnabledDisabledFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover enabled controls, disabled fieldset descendants, first-legend exemption, later legends, disabled optgroups, and options under a disabled select.
- [x] Exercise `:is()`, `:where()`, `:not()`, and relative `:has()` with enabled/disabled states.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [x] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/650-stage-2-css-enabled-disabled-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `1208d28dca790eda8fc21a52c553705f0ff333ca`.
- No production change; this stage exercises the existing HTML form-control disabledness model through functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## CI correction

- Initial test commit `1208d28dca790eda8fc21a52c553705f0ff333ca` failed on all three platforms because `input:not(:disabled)` correctly matches a same-local-name SVG element: SVG is not an HTML form control, so `:disabled` is false.
- Corrected the expected set to include `#svg-input` in `56bf430d4544f571089602616ad5b4228c946f2e`.
- No production change; corrected-head CI pending.


## Corrected-head validation progress

- [x] Corrected commit `56bf430d4544f571089602616ad5b4228c946f2e` passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows (Go run `50462943000`).
- [ ] Bounded CSS fuzz workflow `50462943008` remained in progress at last check.


## Final validation

- [x] Corrected-head `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50462943000`).
- [x] Corrected-head `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50462943000`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50462943008`).
