# Stage 392 — Run CSS namespace at-rule fuzzing in CI

## Goal

Ensure the deterministic namespace at-rule fuzz target is exercised by the repository's bounded GitHub Actions fuzz workflow.

## Audit findings

- Root `css_test.go` defines `FuzzCSSNamespaceAtRuleDeterminism` with literal, escaped, malformed, quoted, unquoted, and lookalike namespace URL seeds.
- `.github/workflows/css-has-fuzz.yml` runs other CSS fuzz targets but did not execute the namespace at-rule target.
- The workflow already disables CGO, constrains `GOMAXPROCS`, and uses bounded fuzz durations.

## Planned changes

- Add one 30-second step for `FuzzCSSNamespaceAtRuleDeterminism`.
- Keep the existing workflow triggers and timeout; do not make fuzzing a gate for continued development.
- Record exact-head workflow results.

## Progress

- [x] Confirm the namespace fuzz target exists in root `css_test.go`.
- [x] Add a bounded namespace at-rule fuzz step to the existing CSS fuzz workflow.
- [ ] Verify the workflow executes the target successfully on the exact commit.

## Status

WORKFLOW CHANGE COMMITTED; VALIDATION PENDING. A failed or queued fuzz run will be recorded and will not block Stage 393.
