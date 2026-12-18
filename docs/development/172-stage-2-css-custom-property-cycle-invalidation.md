# Stage 172 — CSS custom-property cycle invalidation

## Goal

Ensure a cyclic custom-property dependency invalidates every property in the cycle at computed-value time. A fallback nested inside the cycle must not incorrectly break the cycle; a fallback at the external use site may recover from the invalid custom property.

## Audit findings

- `resolveCSSCustomProperty` detects a repeated name by returning `(false)` for that lookup.
- `resolveCSSVariables` currently treats any failed lookup as eligible for the local `var()` fallback.
- This can allow an internal fallback to turn a cyclic dependency into a successful value, although the entire cycle should be invalid.

## Plan

1. Add regressions for two-node and longer cycles containing internal fallbacks, plus external-use-site fallback recovery.
2. Separate cycle invalidation from ordinary missing/invalid reference failure so fallbacks inside a cycle cannot suppress cycle invalidation.
3. Preserve ordinary missing-variable fallback behavior and nested fallback evaluation outside cycles.
4. Keep tests in root `css_test.go`; validate exact production head with Go tests/vet and bounded CSS Fuzz. CI remains non-blocking.

## Progress

- [x] Audited recursive resolution and identified that a repeated stack name is currently indistinguishable from an ordinary failed lookup at the fallback site.
- [x] Added two-node and three-node cycles with internal fallbacks, external-use-site fallback recovery, invalid cycle without external fallback, and ordinary missing-reference fallback tests in root `css_test.go` (test commit `e04edcce`).
- [ ] Propagate cycle invalidation through all members of the active resolution chain.
- [x] Pre-fix Ubuntu test run `50259849222` failed on the expected cycle cases, confirming the regression.
- [ ] Exact production head `c14e0462`: Ubuntu/Windows tests in progress and macOS queued in run `50259887582`; bounded Fuzz pending.
