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
- [x] Inspect initial run [50416732984](https://github.com/jilieryuyi/go-headless/actions/runs/50416732984); it failed before job creation because the shell command lines were malformed.
- [x] Correct the declaration and namespace fuzz commands to use simple unquoted regular-expression arguments.
- [ ] Verify the corrected workflow executes the target successfully on the exact commit.

## Status

WORKFLOW CHANGE AND COMMAND-LINE CORRECTION COMMITTED; VALIDATION PENDING. Stage 391's first follow-up fuzz run failed during compilation; Stage 393 corrects the parser before the next workflow attempt. A failed or queued fuzz run will be recorded and will not block Stage 393.
