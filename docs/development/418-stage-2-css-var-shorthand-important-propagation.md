# Stage 418 — CSS var()-backed shorthand importance propagation

## Goal

Verify that longhands expanded from a variable-backed shorthand retain the originating declaration's `!important` priority and compete correctly against independently authored longhands.

## Planned changes

- Test normal variable-backed shorthand against an important longhand.
- Test important variable-backed shorthand against a later normal longhand.
- Test important variable-backed shorthand against an important longhand using source order.
- Verify every expanded box-model side uses the expected value.
- Keep tests in root `css_test.go`; fix only proven candidate-priority defects.

## Progress

- [x] Stage 416 covered shorthand substitution validity and source order.
- [x] Stage 417 covered CSS-wide keyword strings produced by substitution.
- [x] Add `TestCSSVarBackedShorthandPreservesImportantPriority` in root `css_test.go` (`4c43d65`) covering normal shorthand versus important longhand, important shorthand versus later normal longhand, and important source-order ties.
- [x] Audited candidate expansion: generated longhands carry the shorthand's `important`, specificity, and source-order metadata; no implementation defect was established.
- [ ] Go CI [50421657258](https://github.com/jilieryuyi/go-headless/actions/runs/50421657258) and CSS fuzz [50421657201](https://github.com/jilieryuyi/go-headless/actions/runs/50421657201) are queued for test commit `4c43d65`. Local Go tests/vet have not been run. CI does not block Stage 419.

## Status

IMPLEMENTED; VALIDATION PENDING.
