# Stage 204 — Diagnose CSS :has() relative-selector fuzz failure

## Goal

Determine why the bounded `FuzzCSSHasRelativeSelectorNoPanic` step failed in Stage 203's exact-head workflow, preserve a deterministic reproducer if one exists, and fix only a demonstrated parser/matcher defect.

## Plan and progress

- [x] Identify the failing workflow step: `Run bounded relative-selector fuzzing` in Actions run [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688).
- [x] Inspect the existing `FuzzCSSHasRelativeSelectorNoPanic` target and its seed corpus in root `css_test.go`.
- [ ] Retrieve detailed runner output or reproduce the failure locally; the available job summary does not expose the failing input or stack trace.
- [ ] If reproducible, add the minimized input as a regression/seed in root `css_test.go` and fix the narrowest production defect in `css.go`.
- [ ] Re-run focused/full tests, vet, exact-head cross-platform CI, and bounded relative-selector Fuzz.

## Constraints

- Keep all CSS relative-selector tests and fuzz targets together in root `css_test.go`.
- Do not infer a root cause from a failed step summary; record unknowns explicitly.
- Do not change production code without a reproducible defect.
- CI failures remain non-blocking for other planned development.

## Initial investigation

The failing workflow reports only the relative-selector Fuzz step as failed; subsequent fuzz steps were skipped. The existing target parses arbitrary relative-selector input, skips invalid inputs, and invokes `matchesCSSHas` twice against a fixed DOM to assert deterministic results. Detailed failure output is not exposed by the current job-step summary, so a root cause is not yet established.

## Verification

Pending failure reproduction and exact-head reruns.
