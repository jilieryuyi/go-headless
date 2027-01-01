# Stage 194 — CSS rule-block scanner recovery invariants

## Goal

Extend malformed-input coverage from declaration parsing to the complete stylesheet rule scanner. Assert repeatable rule extraction and validity of every emitted selector/declaration while exercising nested at-rules, mismatched delimiters, malformed strings, escapes, comments, and recovery boundaries.

## Plan and progress

- [x] Audit `parseCSS`, `findCSSBlockStart`, and `findCSSBlockEnd` plus existing malformed-rule regressions.
- [x] Add bounded rule-scanner Fuzz target with nested/malformed stylesheet seeds.
- [x] Assert deterministic rule extraction, non-empty selector groups, valid emitted properties, and valid declaration values.
- [x] Add table-driven regression proving malformed nested rules do not consume a subsequent independent top-level rule.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded CSS fuzz; record exact-head results.

## Findings

- Existing tests cover selected recovery paths, but no Fuzz target currently exercises `parseCSS` as a whole.
- The block scanner intentionally distinguishes nested component delimiters from the outer rule brace and has recovery heuristics around malformed component values. A whole-parser invariant target is needed to protect these interacting paths.
- No production-code change is justified by the current audit alone; this stage will only change implementation if a reproducible invariant violation is found.

## Implementation

- Added `FuzzCSSRuleBlockScannerInvariants` to root `css_test.go`. It bounds input at 8192 bytes, seeds valid and malformed rules/at-rules, crossed delimiters, malformed strings, escaped delimiters, comments, and unclosed component values.
- The Fuzz target asserts repeatable `parseCSS` output, non-empty selector groups, valid emitted property names, and non-empty structurally valid declaration values.
- Added `TestParseCSSRuleScannerRecoversIndependentRulesAfterMalformedBlocks` for malformed nested-function and nested-at-rule recovery. Existing malformed-string recovery coverage was reused rather than duplicated.
- Removed an overlapping test fixture after reviewing existing `TestParseCSSRecoversAfterUnterminatedStringInRuleBody`; this preserves the established behavior that the malformed first rule can still yield its valid trailing declaration.
- All CSS tests remain in root `css_test.go`. Audit did not establish a production-code defect, so no speculative parser change was made.

## Verification

- Initial Fuzz/regression commit: `184de984f5aa6a93cec36f5f0e97a8a14463f18e`.
- Corrected final code-test head: `7fd3722fbd20f1ce15753b0014a1e9e1f098caee`.
- Exact-head CI and Fuzz status pending; local Go tests/vet were not run in this GitHub-only editing session.
