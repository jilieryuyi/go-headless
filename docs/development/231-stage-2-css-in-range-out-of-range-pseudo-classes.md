# Stage 231 — CSS :in-range / :out-of-range pseudo-classes

## Goal

Add bounded static range-state matching for number and range inputs.

## Plan and progress

- [x] Audit pseudo-class normalization and existing constraint-validation helpers.
- [x] Add root css_test.go coverage for min/max boundaries, defaults for range, invalid numeric values, and unsupported controls.
- [x] Implement :in-range and :out-of-range for number/range inputs with applicable bounds.
- [x] Add composition regressions with :valid, :invalid, :disabled, and :not().
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Only input type=number and input type=range are modeled.
- Number inputs require at least one parseable min/max bound; range inputs use default bounds 0 and 100 when omitted.
- Empty or malformed values do not match either pseudo-class; disabled controls and non-range-capable controls are excluded.
- Numeric parsing uses Go float64 and does not model HTML step mismatch, date/time ranges, locale-specific input, runtime value changes, or full HTML sanitization.
- Invalid min/max attributes are ignored in this bounded model.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending. CI delays/failures do not block independent work.
