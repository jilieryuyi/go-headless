# Stage 866 — Isolate Test262 harness compilation from test diagnostics

**Status: implementation and regressions committed; exact-head verification pending**

## Context

The executor currently concatenates baseline and declared harness includes with the Test262 test source and compiles the combined string as one Program. For parse/early-negative cases, any compiler SyntaxError in an included harness can therefore be mistaken for the expected error in the test body. It also means the executor cannot accurately report a broken harness separately from a negative test result.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [x] Compile harness prelude separately and report harness compilation failures as FAIL, never as a passing negative test.
- [x] Execute harness prelude in the same per-case Runtime before compiling/running the test source, preserving shared globals and include order.
- [x] Match parse/early negative expectations only against compilation of the test source itself.
- [ ] Preserve async $DONE installation, runtime-negative matching, and existing include precedence/deduplication.
- [x] Add colocated executor regressions for malformed caller-supplied harness plus valid negative source, and valid harness plus expected parse-negative source.
- [x] Document the separate harness/test execution boundary and limitations.
- [ ] Run focused JS tests and exact-head cross-platform CI; CI failures remain non-blocking.

## Progress

- Executor isolation: `e6373ef398a77c3613e4ef0606d2c31dd610ba66`.
- Regression tests: `e676de5931ec1701e938f6d61552098d222ff33c`.
- README boundary note committed; focused and exact-head CI verification pending.

## Constraints

- Do not silently skip or ignore malformed harness files.
- Do not merge separate harness and test scripts into one source string for compilation.
- Keep all harness includes and the test in one isolated Runtime so global bindings remain shared.
- Do not claim complete Test262 harness compatibility.

## Implementation outline

1. Archive and register the plan.
2. Compile the harness prelude independently, then create the case Runtime and install host/async callbacks.
3. Execute harness scripts before compiling the test source.
4. Match parse/early negative diagnostics only against test-source compilation.
5. Add colocated regressions, update README/progress docs, and trigger CI.
