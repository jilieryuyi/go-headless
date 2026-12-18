# Stage 261 — CSS validity and pseudo-class regression corrections

## Goal

Fix behavioral failures exposed once Stage 260 restored compilation of the CSS test suite.

## Plan and progress

- [x] Inspect exact-head CI logs and isolate failing selectors.
- [ ] Ensure datalist descendants are neither `:valid` nor `:invalid`, while preserving the existing behavior for disabled and readonly controls.
- [ ] Ensure a checked radio member satisfies the required group's missing-value constraint for all group members.
- [ ] Diagnose and fix the type-qualified `progress:not(:indeterminate)` selector regression.
- [ ] Keep tests in the existing CSS-focused test files.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Verification evidence

Actions run [50299393200](https://github.com/jilieryuyi/go-headless/actions/runs/50299393200) compiled the package after Stage 260, then failed three test groups:

- `TestCSSIndeterminatePseudoClassIsAcceptedInSelectorLists`: `progress:not(:indeterminate)` did not match.
- `TestCSSRequiredRadioGroupBecomesValidWhenAnyMemberIsChecked`: the checked group did not clear missing-value validity for the required member.
- `TestCSSDatalistDescendantsAreBarredFromConstraintValidation` and `TestCSSDatalistDescendantsDoNotInvalidateFieldset`: datalist descendants incorrectly matched `:valid`.

The Ubuntu job ran tests and did not reach vet after test failures. Windows and macOS results remain pending.

## Status

- Failure diagnosis complete; implementation and regression corrections pending.
