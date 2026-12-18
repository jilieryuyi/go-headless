# Stage 273 — Range input step-value sanitization

## Goal

Align range-input step mismatch with HTML's range value sanitization. Number inputs continue to report step mismatch; range inputs are rounded to the nearest step-aligned value within their bounds when such a value exists, preferring the greater value on exact ties.

## Plan and progress

- [x] Audit `isCSSInputStepMismatch` and identify raw range-value mismatch handling as inconsistent with the range state algorithm.
- [ ] Preserve exact rational arithmetic and number-input behavior.
- [ ] Derive the range step base and nearest in-bounds step-aligned value.
- [ ] Prefer the candidate nearest positive infinity when two are equally close.
- [ ] Keep mismatch only if no aligned value exists within the effective bounds.
- [ ] Add colocated tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — Range state and step mismatch sanitization](https://html.spec.whatwg.org/multipage/input.html#range-state-(type=range)).

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Added exact-rational floor/ceiling and nearest-step helpers.
- [x] Range values are sanitized against effective min/max bounds and step base; ties select the greater candidate.
- [x] `step=any` bypasses rounding; if no step-aligned value exists within the effective bounds, mismatch remains.
- [x] Preserved the existing number-input step mismatch path.
- [x] Added colocated tests for default-step rounding, tie-up behavior, upper bounds, `step=any`, and number-input mismatch.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commits: [a4389260bb4ee348459657e9e1fc2a86bc2e3b1a](https://github.com/jilieryuyi/go-headless/commit/a4389260bb4ee348459657e9e1fc2a86bc2e3b1a), [e0c66b665b1011eac2e433067a0f0f7f7f57c62e](https://github.com/jilieryuyi/go-headless/commit/e0c66b665b1011eac2e433067a0f0f7f7f57c62e).
Test commit: [29bdde37ebc4fa057091a4f6a7212b69e58c9b9d](https://github.com/jilieryuyi/go-headless/commit/29bdde37ebc4fa057091a4f6a7212b69e58c9b9d).

## CI diagnosis and correction

The first exact-head run [50304200879](https://github.com/jilieryuyi/go-headless/actions/runs/50304200879) exposed an existing regression that still expected a range control with `step=2` and `value=3` to be invalid. Under the HTML range state, the user agent sanitizes a step mismatch to the nearest allowed value (ties toward positive infinity), so the control is valid when an in-bounds step value exists. Updated the legacy assertion to expect `:valid` and explicitly not `:invalid`.

- [x] Correct the old range step-mismatch expectation.
- [ ] Re-run exact-head full tests, vet, and cross-platform CI.

Correction commit: [4b752761af997efbcfe7e7efb99b02c1f1858f7f](https://github.com/jilieryuyi/go-headless/commit/4b752761af997efbcfe7e7efb99b02c1f1858f7f).

## CI update

- [x] Corrected exact-head run [50304365704](https://github.com/jilieryuyi/go-headless/actions/runs/50304365704): Ubuntu and Windows full tests and vet passed.
- [ ] macOS was queued at last check.
