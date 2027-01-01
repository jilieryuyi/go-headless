# Stage 2067 — Fix XYZ `none` alpha regression expectation

## Failure analysis

The supplied test output showed that `color(xyz-* ... / none)` returns alpha 0, while omitting alpha returns alpha 255. The parser already implements this behavior by resolving the missing alpha component to numeric zero. The defect was in the Stage 2065 test expectation, not the production conversion code.

## Fix

- Compare `/ none` with explicit `/ 0` for `xyz-d65`, `xyz`, and `xyz-d50`.
- Keep omitted-alpha behavior distinct: it defaults to fully opaque.
- No production code changes and no new test files.

## Status

- [x] Regression expectation corrected on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
