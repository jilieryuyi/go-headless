# Stage 301 — Readonly applicability and constraint validation

## Goal

Align constraint-validation candidacy with readonly applicability. The readonly attribute only bars validation for input types that support readonly; unsupported readonly attributes on checkbox/radio and other non-readonly input states must not suppress required-state validation.

## Plan and progress

- [x] Audit `isCSSConstraintValidationCandidate` against the existing readonly applicability helper.
- [x] Identify that the candidate check currently treats every readonly input as barred, including types where readonly is inapplicable.
- [ ] Add colocated regression tests for required checkbox/radio controls carrying readonly.
- [ ] Correct candidate applicability while preserving textarea and readonly-capable input behavior.
- [ ] Review adjacent validity tests and record CI status independently; CI does not block Stage 302.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.

## Status

AUDIT FINDING CONFIRMED IN SOURCE. Implementation and regression coverage are in progress.
