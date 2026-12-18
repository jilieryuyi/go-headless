# Stage 194 — CSS rule-block scanner recovery invariants

## Goal

Extend malformed-input coverage from declaration parsing to the complete stylesheet rule scanner. Assert repeatable rule extraction and validity of every emitted selector/declaration while exercising nested at-rules, mismatched delimiters, malformed strings, escapes, comments, and recovery boundaries.

## Plan and progress

- [x] Audit `parseCSS`, `findCSSBlockStart`, and `findCSSBlockEnd` plus existing malformed-rule regressions.
- [ ] Add bounded rule-scanner Fuzz target with nested/malformed stylesheet seeds.
- [ ] Assert deterministic rule extraction, non-empty selector groups, valid emitted properties, and valid declaration values.
- [ ] Add table-driven regressions proving malformed nested rules do not consume a subsequent independent top-level rule.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded CSS fuzz; record exact-head results.

## Findings

- Existing tests cover selected recovery paths, but no Fuzz target currently exercises `parseCSS` as a whole.
- The block scanner intentionally distinguishes nested component delimiters from the outer rule brace and has recovery heuristics around malformed component values. A whole-parser invariant target is needed to protect these interacting paths.
- No production-code change is justified by the current audit alone; this stage will only change implementation if a reproducible invariant violation is found.

## Implementation

Pending.

## Verification

Pending exact-head verification.
