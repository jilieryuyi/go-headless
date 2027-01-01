# Stage 862 — Support Test262 early-phase negative diagnostics

**Status: implementation committed; exact-head verification pending**

## Context

Test262 negative metadata distinguishes `parse` and `early` phases. The current classifier and executor accept only `parse` and `runtime`, so every `early` negative test is classified as unsupported even though the current compiler reports syntax/early diagnostics through its structured `CompilerSyntaxError` type. Treating the two phases as the same diagnostic family is a bounded bridge until the parser exposes finer-grained diagnostic categories.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [x] Recognize `early` as a valid negative phase in the metadata classifier.
- [x] Execute early-negative cases using the structured compiler SyntaxError diagnostic matcher, without matching formatted error strings.
- [ ] Keep runtime-negative checks unchanged and reject resolution/unknown phases.
- [x] Add colocated classifier and executor regressions in `js/test262_metadata_test.go` and `js/test262_executor_test.go`.
- [x] Document the limited phase mapping and its diagnostic-granularity limitation.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

## Progress

- Classifier: `de2abaef4fe906b1bdb93d61344f558d0e49974a`.
- Executor: `f37b7ebc8ad08f9a5a2f2ec2d5552e90064953af`.
- Classifier tests: `64a5588ba67a4a29bb6e5e2e667e9e71712e9e65`.
- Executor tests (including duplicate-lexical early-error fixture): `1212d2cdb3c4edec98fcfb49f0698fedbf0b8d8e`.
- README boundary note committed; focused and exact-head CI verification pending.

## Constraints

- Do not claim complete Test262 early-error coverage.
- Do not infer error types from formatted diagnostics.
- Do not weaken parse-negative or runtime-negative matching.
- Keep tests beside the metadata classifier and executor.

## Implementation outline

1. Confirm compiler early errors are surfaced as `*CompilerSyntaxError`.
2. Accept `early` in classification and route it through the existing structured syntax diagnostic check.
3. Add positive/negative tests for early SyntaxError and unsupported resolution/unknown phases.
4. Update Test262 documentation and progress records.
5. Trigger CI and continue development regardless of the outcome.
