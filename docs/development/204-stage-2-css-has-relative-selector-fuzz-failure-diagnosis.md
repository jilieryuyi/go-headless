# Stage 204 — Diagnose CSS :has() relative-selector fuzz failure

## Goal

Determine why the bounded `FuzzCSSHasRelativeSelectorNoPanic` step failed in Stage 203's exact-head workflow, preserve a deterministic reproducer if one exists, and fix only a demonstrated parser/matcher defect.

## Plan and progress

- [x] Identify the failing workflow step: `Run bounded relative-selector fuzzing` in Actions run [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688).
- [x] Inspect the existing `FuzzCSSHasRelativeSelectorNoPanic` target and its seed corpus in root `css_test.go`.
- [x] Retrieve runner logs and identify the actual failure: the new test file did not compile because two raw-string literals had an accidental backslash before the opening backtick.
- [x] Correct both malformed Go test literals in root `css_test.go`; no production change was warranted.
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


## Root cause and correction

- Retrieved job logs for Go run [50277857606](https://github.com/jilieryuyi/go-headless/actions/runs/50277857606) and Fuzz run [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688).
- Both failures originated at `css_test.go:6646:14`: an accidental backslash before the opening Go raw-string delimiter made the test file syntactically invalid. The Fuzz command therefore failed during package setup, before executing the fuzz target.
- Removed the two accidental backslashes; fix commit: `0f651049290a8d0ccfc90d5d7ab5600f918850cf`.
- No runtime fuzz input or production defect was found in this diagnosis. Exact-head revalidation remains pending.

- Corrected-head Go run [50278063896](https://github.com/jilieryuyi/go-headless/actions/runs/50278063896) and bounded Fuzz run [50278063934](https://github.com/jilieryuyi/go-headless/actions/runs/50278063934) have started; exact results pending.

- A first correction removed the stray backslash before the opening raw-string delimiter but left a trailing backslash before the closing delimiter. Go run [50278063896](https://github.com/jilieryuyi/go-headless/actions/runs/50278063896) then compiled and reported both new test cases as invalid selectors (the raw selector strings ended with `\`).
- Removed the remaining trailing backslashes in commit `5335bf0f1d8de33ee45318d79eb1fce57ea39850`.
- Revalidation: Go run [50278222915](https://github.com/jilieryuyi/go-headless/actions/runs/50278222915); bounded Fuzz run [50278222814](https://github.com/jilieryuyi/go-headless/actions/runs/50278222814). Both pending at latest check.


## Corrected-head validation update

- The bounded `FuzzCSSHasRelativeSelectorNoPanic` step passed in run [50278222814](https://github.com/jilieryuyi/go-headless/actions/runs/50278222814), confirming the prior failure was fixture syntax only and the target itself completed successfully.
- Ubuntu and Windows full Go test/vet jobs passed in run [50278222915](https://github.com/jilieryuyi/go-headless/actions/runs/50278222915); macOS was queued at last check.
- Stage 204 diagnosis is complete; remaining platform verification is tracked in Stage 203/205.


## Final bounded Fuzz evidence

- Run [50278474185](https://github.com/jilieryuyi/go-headless/actions/runs/50278474185) completed successfully.
- `FuzzCSSHasRelativeSelectorNoPanic` and the remaining CSS/dependency bounded fuzz steps all passed.
- The diagnosed failure was confined to malformed Go raw-string test fixtures; no production runtime defect was found.
