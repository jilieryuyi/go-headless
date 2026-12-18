# Stage 287 — Range pseudo-class applicability versus validity candidacy

## Goal

Separate `:in-range` / `:out-of-range` applicability from constraint-validation candidacy. Range pseudo-classes describe whether a supported numeric input value lies within its declared range; disabled and readonly states bar constraint validation but do not erase the input's range limits.

## Plan and progress

- [x] Audit existing numeric range tests and `isCSSInputInRange` call sites.
- [x] Confirm `isCSSInputInRange` currently rejects every control barred from constraint validation before checking type and bounds.
- [x] Add colocated regressions for disabled and readonly number inputs that remain in/out of range.
- [x] Preserve validity/aggregate-validity exclusion with explicit `:valid` / `:invalid` negative assertions.
- [x] Cover inclusive min/max equality and one-sided bounds.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Implementation boundary

Only `:in-range` / `:out-of-range` applicability is decoupled. `:valid`, `:invalid`, and aggregate form/fieldset validity must continue to use constraint-validation candidacy and must not treat disabled or readonly controls as validation failures.

## Status

- Regression tests added and matcher adjusted to decouple range pseudo-classes from validation candidacy.
- Test/fix commit: [41c20336413371fe6f6d0b598fe2d5220e051904](https://github.com/jilieryuyi/go-headless/commit/41c20336413371fe6f6d0b598fe2d5220e051904).
- CI validation pending.
