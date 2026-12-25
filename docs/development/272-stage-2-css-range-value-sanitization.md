# Stage 272 — Range input value sanitization for range pseudo-classes

## Goal

Align static `:in-range` / `:out-of-range` matching for `input[type=range]` with the HTML range value sanitization algorithm. Unlike number inputs, range controls always have a numeric value: absent, empty, or malformed values resolve to the default, and values outside valid bounds are clamped.

## Plan and progress

- [x] Audit the current raw-attribute range matcher and identify the mismatch with range control value semantics.
- [ ] Compute default minimum/maximum (0 and 100) and the midpoint default, or minimum when maximum is below minimum.
- [ ] Sanitize missing/empty/invalid values to the default and clamp values to valid bounds.
- [ ] Preserve number input behavior.
- [ ] Add colocated `css_test.go` coverage for default/custom bounds, malformed and empty values, clamping, reversed bounds, and validity composition.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards references

- [HTML Standard — Range state](https://html.spec.whatwg.org/multipage/input.html#range-state-(type=range)).
- [MDN — input type=range value and validation](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/range).

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Implemented range default bounds (min 0, max 100) and midpoint default; when max is below min, the default is min.
- [x] Missing, empty, and malformed values use the default; explicit underflow/overflow values clamp to the effective bounds.
- [x] Preserved number input behavior, including explicit-value and at-least-one-bound requirements.
- [x] Updated prior expectations that incorrectly treated out-of-bounds range markup values as `:out-of-range`.
- [x] Added colocated `css_test.go` regressions for default/custom values, clamping, reversed bounds, and `:in-range`/`:valid` composition.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [e3a65c0871fc2f8cfb666acfea162a58bcea0c07](https://github.com/jilieryuyi/go-headless/commit/e3a65c0871fc2f8cfb666acfea162a58bcea0c07).
Test commit: [eb6b215182c7cd4cbe16f4f1ba9ddfba29b0d260](https://github.com/jilieryuyi/go-headless/commit/eb6b215182c7cd4cbe16f4f1ba9ddfba29b0d260).

## CI update

- [x] Exact-head Go workflow [50303843623](https://github.com/jilieryuyi/go-headless/actions/runs/50303843623): Ubuntu full tests and vet passed; Windows full tests and vet passed.
- [ ] macOS remains queued at last check.
- CSS relative-selector fuzz workflow [50303843498](https://github.com/jilieryuyi/go-headless/actions/runs/50303843498) was still running at last check; it is separate from the Go test matrix.

## CI update

- [x] Exact-head run [50303843623](https://github.com/jilieryuyi/go-headless/actions/runs/50303843623): Ubuntu and Windows full tests and vet passed.
- [ ] macOS was queued at last check.
