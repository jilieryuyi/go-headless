# Stage 287 — Range pseudo-class applicability versus validity candidacy

## Goal

Separate `:in-range` / `:out-of-range` applicability from constraint-validation candidacy. Range pseudo-classes describe whether a supported numeric input value lies within its declared range; disabled and readonly states bar constraint validation but do not erase the input's range limits.

## Plan and progress

- [x] Audit existing numeric range tests and `isCSSInputInRange` call sites.
- [x] Confirm `isCSSInputInRange` currently rejects every control barred from constraint validation before checking type and bounds.
- [ ] Add colocated regressions for disabled and readonly number inputs that remain in/out of range.
- [ ] Preserve the validity/aggregate-validity behavior that excludes barred controls.
- [ ] Cover inclusive min/max equality and one-sided bounds, ensuring existing invalid-bound handling remains unchanged.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Implementation boundary

Only `:in-range` / `:out-of-range` applicability is decoupled. `:valid`, `:invalid`, and aggregate form/fieldset validity must continue to use constraint-validation candidacy and must not treat disabled or readonly controls as validation failures.

## Status

- Plan recorded; tests and implementation pending.
