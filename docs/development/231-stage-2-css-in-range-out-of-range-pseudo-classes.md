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

## Implementation and CI update

- Implementation: [`655bcab67c3d5a8b3e7ac490361574769b26f088`](https://github.com/jilieryuyi/go-headless/commit/655bcab67c3d5a8b3e7ac490361574769b26f088).
- Regression tests: [`b0b57d7c3fcc5e493565d46ed7c1ac41d919be45`](https://github.com/jilieryuyi/go-headless/commit/b0b57d7c3fcc5e493565d46ed7c1ac41d919be45).
- Roadmap update: `05b56c26fafb2321a6c0499f96d066d52d4d11b5`; master-plan update: `1aa442d47cb8edc48d3c32811716619eeef97691`.
- CI runs are tracked below; queued/in-progress jobs are not treated as passing. No local test execution is claimed.
