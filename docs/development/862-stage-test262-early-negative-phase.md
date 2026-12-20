# Stage 862 — Support Test262 early-phase negative diagnostics

**Status: planned; implementation not started**

## Context

Test262 negative metadata distinguishes `parse` and `early` phases. The current classifier and executor accept only `parse` and `runtime`, so every `early` negative test is classified as unsupported even though the current compiler reports syntax/early diagnostics through its structured `CompilerSyntaxError` type. Treating the two phases as the same diagnostic family is a bounded bridge until the parser exposes finer-grained diagnostic categories.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [ ] Recognize `early` as a valid negative phase in the metadata classifier.
- [ ] Execute early-negative cases using the structured compiler SyntaxError diagnostic matcher, without matching formatted error strings.
- [ ] Keep runtime-negative checks unchanged and reject resolution/unknown phases.
- [ ] Add colocated classifier and executor regressions in `js/test262_metadata_test.go` and `js/test262_executor_test.go`.
- [ ] Document the limited phase mapping and its diagnostic-granularity limitation.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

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
