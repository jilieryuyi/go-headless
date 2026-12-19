# Stage 463 — Escaped identifiers in CSS custom-property dependency cycles

## Goal

Ensure CSS escape decoding is applied consistently while extracting dependency edges for cycle detection, including escaped `var` function names and escaped custom-property identifiers.

## Planned changes

- Audit `findCSSVarFunctionOpen`, `decodeCSSCustomPropertyName`, and `cssCustomPropertyReferences` as used by dependency graph construction.
- Add a child-local cycle where one reference uses an escaped custom-property identifier; cycle members must be invalidated and restore inherited computed values.
- Add a cycle where the `var` function name itself is escaped; it must participate in cycle detection rather than bypass it.
- Add a non-cyclic escaped reference control to verify normal substitution still resolves.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 464.

## Progress

- [x] Audit `findCSSVarFunctionOpen` (decodes escaped function identifiers), `decodeCSSCustomPropertyName`, and `cssCustomPropertyReferences` (records decoded names for graph edges).
- [x] Add `TestCSSCustomPropertyCyclesRecognizeEscapedIdentifiers` in root `css_test.go`, covering a cycle through `--t\\6f ne`, an escaped `v\\61r()` function cycle, and a non-cyclic escaped function/reference control.
- [x] No implementation change indicated by the audit; existing escape-aware extraction handles these forms.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `cba2c52983ecfdb286733204a82b7a9bcaa192a0` checked; workflow runs: Go queued [50428095837](https://github.com/jilieryuyi/go-headless/actions/runs/50428095837); CSS has relative-selector fuzz in_progress [50428095832](https://github.com/jilieryuyi/go-headless/actions/runs/50428095832).

## Status

IMPLEMENTED; VALIDATION PENDING.
