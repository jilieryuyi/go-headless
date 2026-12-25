# Stage 287 — Range pseudo-class applicability versus validity candidacy

## Goal

Verify the existing `:in-range` / `:out-of-range` applicability matrix against control type, constraint-validation candidacy, and numeric boundary rules. Disabled and readonly controls are barred from constraint validation and therefore must not match these range pseudo-classes in this implementation.

## Plan and progress

- [x] Audit existing numeric range tests and `isCSSInputInRange` call sites.
- [x] Confirm `isCSSInputInRange` currently rejects every control barred from constraint validation before checking type and bounds.
- [x] Add colocated regressions for disabled and readonly number inputs that remain in/out of range.
- [x] Preserve validity/aggregate-validity exclusion with explicit `:valid` / `:invalid` negative assertions.
- [x] Cover inclusive min/max equality and one-sided bounds.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Implementation boundary

The audit and CI exposed that the existing constraint-validation gate is intentional: the repository already asserts disabled controls do not match `:out-of-range`. An attempted decoupling was rejected by those regression tests and reverted. The final change is test-only; no matcher behavior was altered.

## Status

- Added colocated coverage for disabled/readonly barriers, supported input types, missing/invalid bounds, range defaults, inclusive bounds, and one-sided limits.
- Final test commit: [e6fa06d6722ba1d61d8cba0bb1472b1d3efa4d95](https://github.com/jilieryuyi/go-headless/commit/e6fa06d6722ba1d61d8cba0bb1472b1d3efa4d95).
- The intermediate matcher experiment failed existing Ubuntu regression tests and was reverted in [3dd8ed84](https://github.com/jilieryuyi/go-headless/commit/3dd8ed84e65f382d1f33514f2aca4a8f32dae8b0).
- Exact test commit run [50309875770](https://github.com/jilieryuyi/go-headless/actions/runs/50309875770): Ubuntu and Windows full tests/vet passed; macOS remains queued.
