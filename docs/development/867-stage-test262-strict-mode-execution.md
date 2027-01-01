# Stage 867 — Verify Test262 strictness execution modes

**Status: regression tests committed; exact-head verification pending**

## Context

Stage 864 now rejects metadata that combines `onlyStrict` and `noStrict`, but the executor's behavior for either valid flag should be protected explicitly. It sets the compiler's strict-mode option for `onlyStrict` and leaves the script in the default non-strict mode for `noStrict`; focused execution regressions currently do not prove those semantics.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [x] Add an onlyStrict execution test proving a plain function call has strict `this` semantics.
- [x] Add a noStrict execution test proving a plain function call receives the global object as `this`.
- [ ] Keep default mode unchanged and preserve the conflicting-flags guard from Stage 864.
- [x] Add tests beside the Test262 executor in `js/test262_executor_test.go`.
- [x] Document the verified strictness-mode boundary.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

## Progress

- Strict/non-strict mode regressions: `b8cf93ced1908cdf3b53e6c0aff9444f9a300a82`.
- Existing executor mode selection required no code change; focused and exact-head CI verification pending.

## Constraints

- Do not add automatic strict-mode injection for tests without flags.
- Do not change harness include execution semantics.
- Do not claim all strict-mode Test262 cases are supported merely because this mode-selection behavior is verified.

## Implementation outline

1. Archive and register the plan.
2. Add positive `onlyStrict` and `noStrict` behavior tests.
3. Change executor code only if the tests expose a mismatch.
4. Update Test262 README and progress docs, then trigger CI.
