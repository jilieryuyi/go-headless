# Stage 864 — Reject conflicting Test262 strictness flags

**Status: planned; implementation not started**

## Context

The Test262 metadata flags `onlyStrict` and `noStrict` express mutually exclusive script-mode requirements. The classifier currently checks each flag independently, and the executor iterates flags in source order, so malformed metadata containing both can be silently accepted with order-dependent strictness.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [ ] Classify metadata containing both `onlyStrict` and `noStrict` as UNSUPPORTED with one deterministic reason.
- [ ] Defensively reject the same conflict in the executor when called with a manually constructed READY case.
- [ ] Keep either flag alone supported when the corresponding capability is available.
- [ ] Add colocated classifier and executor regressions in `js/test262_metadata_test.go` and `js/test262_executor_test.go`.
- [ ] Document strictness flag handling and exact-head verification status.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

## Constraints

- Do not change default script strictness.
- Do not infer flag precedence from metadata ordering.
- Do not alter parsing/compilation semantics for valid Test262 cases.
- Keep tests beside their respective metadata and executor modules.

## Implementation outline

1. Detect the mutually exclusive pair in the classifier.
2. Add an executor guard before processing individual flags.
3. Add tests for both flag orders and for each valid flag individually.
4. Update Test262 documentation and progress records.
5. Trigger CI and continue regardless of the outcome.
