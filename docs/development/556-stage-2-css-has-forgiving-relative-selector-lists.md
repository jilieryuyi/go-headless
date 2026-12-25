# Stage 556 — Forgiving relative-selector lists in :has()

## Goal
Implement the forgiving-relative-selector-list behavior required for `:has()`: discard invalid branches while retaining valid branches, and reject the pseudo-class only when no valid branch remains.

## Scope
- Cover valid branches before and after an invalid pseudo-class branch.
- Cover malformed combinator branches that must be discarded independently.
- Cover all-invalid lists, which must not produce a usable selector.
- Keep CSS regression tests in root `css_test.go`; change production code only when the tests demonstrate a defect.

## Progress
- [x] Inspected `parseCSSRelativeSelectorList` and confirmed it rejected the entire list on the first invalid branch.
- [x] Added `TestCSSHasForgivingRelativeSelectorList` for valid-first, valid-last, and all-invalid cases.
- [x] Updated the parser to skip invalid branches and fail only when no valid branches remain.
- [x] CSS relative-selector Fuzz passed on implementation commit `4a25291fb48110e689c800b2ef7cd09ac02e923a` ([50447720468](https://github.com/jilieryuyi/go-headless/actions/runs/50447720468)) and corrected-test commit `dcbe2fc32cf534fb0efdd2fcec7f57fc8bde2a66` ([50447794220](https://github.com/jilieryuyi/go-headless/actions/runs/50447794220)).
- [ ] Go CI remains queued ([50447720520](https://github.com/jilieryuyi/go-headless/actions/runs/50447720520), [50447794162](https://github.com/jilieryuyi/go-headless/actions/runs/50447794162)); stage validation pending.
- [ ] Continue Stage 557 regardless of CI queue/failure.

## Acceptance
- A valid relative-selector branch remains matchable even when another branch is invalid.
- Invalid branches do not broaden matching or affect surviving branches.
- A list with no valid branches is rejected.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction

- [x] Corrected the Go test's CSS source separators to use actual Go newline escapes before relying on CI results.

## CI snapshot

- Parser implementation commit `4a25291fb48110e689c800b2ef7cd09ac02e923a`: CSS Fuzz [50447720468](https://github.com/jilieryuyi/go-headless/actions/runs/50447720468) **in progress**; Go [50447720520](https://github.com/jilieryuyi/go-headless/actions/runs/50447720520) **queued**.
- Test-correction commit `dcbe2fc32cf534fb0efdd2fcec7f57fc8bde2a66`: CSS Fuzz [50447794220](https://github.com/jilieryuyi/go-headless/actions/runs/50447794220) **in progress**; Go [50447794162](https://github.com/jilieryuyi/go-headless/actions/runs/50447794162) **queued**.
- Stage validation remains pending until CI completes.
