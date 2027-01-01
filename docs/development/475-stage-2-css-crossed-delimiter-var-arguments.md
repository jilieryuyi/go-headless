# Stage 475 — Keep crossed delimiters from exposing nested var() commas

## Goal

Verify that function-boundary scanning and var() argument splitting apply the same typed simple-block stack rules when closing delimiters are crossed or unmatched. A mismatched closer must not pop a different opening block or expose a comma that is still nested.

## Planned changes

- Audit `findCSSFunctionEnd` and `splitCSSVarArguments` for identical handling of escaped bytes, comments, strings, and typed block nesting.
- Add direct scanner and argument-splitter tests for crossed delimiters such as `([)]`, including commas before and after the matching bracket closer.
- Add an end-to-end fallback substitution case with crossed delimiters in a nested function and a second top-level fallback comma.
- Add a dependency-graph/runtime parity case to ensure a nested var() reference is discovered and resolved consistently when surrounded by crossed delimiter tokens.
- Keep tests in root `css_test.go`; modify implementation only if focused tests demonstrate a mismatch.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 476.

## Progress

- [x] Audit `findCSSFunctionEnd` and `splitCSSVarArguments`: both use typed simple-block stacks and ignore mismatched closing tokens rather than popping a different opening block.
- [x] Add `TestCSSVarScannerAndArgumentSplitterAgreeOnCrossedDelimiters`, `TestCSSVarFallbackWithCrossedDelimitersResolvesNestedReference`, and `TestCSSCustomPropertyCycleGraphFindsNestedReferenceAcrossCrossedDelimiters` in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a mismatch.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `e8c59e31b574e85125604c3f999c49d8ad048eb7` checked; workflow runs: Go queued [50429509319](https://github.com/jilieryuyi/go-headless/actions/runs/50429509319); CSS has relative-selector fuzz queued [50429509356](https://github.com/jilieryuyi/go-headless/actions/runs/50429509356).

## Status

IMPLEMENTED; VALIDATION PENDING.

## Status

IMPLEMENTED; VALIDATION PENDING.
