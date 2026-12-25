# Stage 275 — Numeric range applicability requires a valid bound

## Goal

For number inputs, CSS `:in-range` and `:out-of-range` only apply when the control has a valid numeric minimum or maximum. A malformed `min`/`max` content attribute does not establish a range limitation. Range inputs retain their built-in default bounds.

## Plan and progress

- [x] Audit `isCSSInputInRange` and identify the distinction between attribute presence and a successfully parsed numeric bound.
- [ ] Determine number-input applicability from valid parsed min/max values.
- [ ] Preserve range input default bounds and applicability.
- [ ] Add colocated tests for malformed-only bounds, mixed bounds, absent bounds, and range defaults.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — range limitations and min/max parsing](https://html.spec.whatwg.org/multipage/input.html#concept-input-min). 
- [HTML Standard — `:in-range` pseudo-class](https://html.spec.whatwg.org/multipage/semantics-other.html#selector-in-range).

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Number-input `:in-range` / `:out-of-range` applicability now requires at least one valid numeric min/max bound; mere attribute presence is insufficient.
- [x] Invalid bound tokens are ignored, while a valid opposite bound continues to establish applicability.
- [x] Range inputs retain their default min/max bounds and range pseudo-class applicability.
- [x] Added colocated regressions for absent bounds, malformed-only bounds, one valid bound, out-of-range values, and range defaults.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [c78e629d6b19f47e8fc510a819f6eb48589bbe07](https://github.com/jilieryuyi/go-headless/commit/c78e629d6b19f47e8fc510a819f6eb48589bbe07).
Test commits: [4842d2e791ce9f4a945be3d22d48cf2dcd5a5a5a](https://github.com/jilieryuyi/go-headless/commit/4842d2e791ce9f4a945be3d22d48cf2dcd5a5a5a), [b5554515235ca70350e11b5f28e09d9da57ab88e](https://github.com/jilieryuyi/go-headless/commit/b5554515235ca70350e11b5f28e09d9da57ab88e).

## CI update

- [x] Exact-head run [50305038877](https://github.com/jilieryuyi/go-headless/actions/runs/50305038877): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remained queued at last check.
