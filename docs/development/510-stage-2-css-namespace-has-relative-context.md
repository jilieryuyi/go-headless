# Stage 510 — Propagate namespace context into :has() relative selectors

## Goal

Close the namespace-context coverage gap left by Stage 509 by exercising namespace-qualified element and attribute selectors nested in the relative selector list accepted by :has().

## Scope and decisions

- Add a focused regression test beside `css.go` in root `css_test.go`.
- Cover a direct relative child selector and a nested forgiving `:is()` selector inside `:has()`.
- Distinguish xlink-qualified `href` from an unnamespaced `href`; preserve the rule that the default namespace applies to element type selectors, not unprefixed attribute selectors.
- Keep this increment test-first and bounded; change production matching code only if the regression demonstrates a real defect.
- CI is evidence, not a gate. Record failures and continue with independent work.

## Verification

- Run the focused namespace test and the full Go test/vet suites when execution is available.
- Track exact-head Linux, macOS, Windows and CSS Fuzz runs; do not mark cross-platform validation complete while jobs are queued or running.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add colocated :has() namespace regression coverage in root `css_test.go`; cover direct relative matching, nested `:is()`, xlink-qualified `href`, and unnamespaced `[href]` under a default element namespace.
- [ ] Run focused/full tests and vet; connected GitHub access does not provide local Go execution.
- [x] Trigger exact-head CI for test commit `bb0165720ea1a2aed1b5b2ee262462c95e0db5f8`: Go run [50439576363](https://github.com/jilieryuyi/go-headless/actions/runs/50439576363) has Ubuntu/Windows in progress and macOS queued; CSS Fuzz run [50439576322](https://github.com/jilieryuyi/go-headless/actions/runs/50439576322) is in progress. Final outcomes pending.
