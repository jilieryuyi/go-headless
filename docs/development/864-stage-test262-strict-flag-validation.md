# Stage 864 — Reject conflicting Test262 strictness flags

**Status: implementation committed; exact-head verification pending**

## Context

The Test262 metadata flags `onlyStrict` and `noStrict` express mutually exclusive script-mode requirements. The classifier currently checks each flag independently, and the executor iterates flags in source order, so malformed metadata containing both can be silently accepted with order-dependent strictness.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [x] Classify metadata containing both `onlyStrict` and `noStrict` as UNSUPPORTED with one deterministic reason.
- [x] Defensively reject the same conflict in the executor when called with a manually constructed READY case.
- [x] Keep either flag alone supported when the corresponding capability is available.
- [x] Add colocated classifier and executor regressions in `js/test262_metadata_test.go` and `js/test262_executor_test.go`.
- [x] Document strictness flag handling; exact-head verification pending.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

## Progress

- Classifier guard: `ffd16291687fafd8f412d69909940b7d134de777`.
- Executor guard: `2c68ddba4c69ac2ff489401a33b0282f46d84447`.
- Classifier regressions: `86018dddf274a656bf35544d223a5bdc2b5f78c5`.
- Executor regressions: `5512fdf2f59ecf1d977a8356a6743851cf0fb138`.
- README updated; focused and exact-head CI verification pending.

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
