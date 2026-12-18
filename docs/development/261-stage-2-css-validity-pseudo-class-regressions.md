# Stage 261 — CSS validity and pseudo-class regression corrections

## Goal

Fix behavioral failures exposed once Stage 260 restored compilation of the CSS test suite.

## Plan and progress

- [x] Inspect exact-head CI logs and isolate failing selectors.
- [x] Ensure datalist descendants are neither `:valid` nor `:invalid`, while preserving the existing behavior for disabled and readonly controls.
- [x] Ensure a checked radio member satisfies the required group's missing-value constraint for all group members.
- [x] Add a focused diagnostic regression to separate parsing, type matching, and `:not()` matching; the root cause and final correction remain pending.
- [ ] Keep tests in the existing CSS-focused test files.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Findings

The remaining progress selector failure was a test-fixture defect: the selector-list fixture contained only an indeterminate progress element, so `progress:not(:indeterminate)` correctly matched nothing. A temporary diagnostic with a determinate progress element confirmed type-qualified `:not()` matching works. The fixture now includes `<progress value="0.5">`; the temporary diagnostic was removed.

## Verification evidence

Actions run [50299393200](https://github.com/jilieryuyi/go-headless/actions/runs/50299393200) compiled the package after Stage 260, then failed three test groups:

- `TestCSSIndeterminatePseudoClassIsAcceptedInSelectorLists`: `progress:not(:indeterminate)` did not match.
- `TestCSSRequiredRadioGroupBecomesValidWhenAnyMemberIsChecked`: the checked group did not clear missing-value validity for the required member.
- `TestCSSDatalistDescendantsAreBarredFromConstraintValidation` and `TestCSSDatalistDescendantsDoNotInvalidateFieldset`: datalist descendants incorrectly matched `:valid`.

The Ubuntu job ran tests and did not reach vet after test failures. Windows and macOS results remain pending.

## Status

- Failure diagnosis complete; implementation and regression corrections pending.
