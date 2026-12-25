# Stage 301 — Readonly applicability and constraint validation

## Goal

Align constraint-validation candidacy with readonly applicability. The readonly attribute only bars validation for input types that support readonly; unsupported readonly attributes on checkbox/radio and other non-readonly input states must not suppress required-state validation.

## Plan and progress

- [x] Audit `isCSSConstraintValidationCandidate` against the existing readonly applicability helper.
- [x] Identify that the candidate check currently treats every readonly input as barred, including types where readonly is inapplicable.
- [x] Add colocated regression tests for required checkbox/radio controls carrying readonly.
- [x] Correct candidate applicability while preserving textarea and readonly-capable input behavior.
- [x] Review adjacent validity helpers and preserve existing readonly-capable input/textarea behavior; CI status is recorded independently.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.

## Status

IMPLEMENTATION AND REGRESSION COVERAGE COMMITTED. Unsupported readonly attributes no longer bar checkbox/radio/range/color input validation; readonly-capable inputs and textarea remain barred. Local tests/vet were not run because no checked-out Go workspace is available. CI status is pending and does not block Stage 302.
