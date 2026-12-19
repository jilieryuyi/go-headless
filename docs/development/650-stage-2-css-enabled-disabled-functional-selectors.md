# Stage 650 — Enabled and disabled controls through functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Extend functional-selector coverage for `:enabled` and `:disabled` across HTML form-associated controls. Verify disabled-fieldset inheritance and first-legend exceptions, disabled optgroups, and the distinction between a disabled select and its options.

## Plan

- [x] Add `TestCSSEnabledDisabledFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover enabled controls, disabled fieldset descendants, first-legend exemption, later legends, disabled optgroups, and options under a disabled select.
- [x] Exercise `:is()`, `:where()`, `:not()`, and relative `:has()` with enabled/disabled states.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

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
