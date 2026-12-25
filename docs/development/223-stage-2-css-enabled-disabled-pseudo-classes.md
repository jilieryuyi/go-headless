# Stage 223 — CSS :enabled and :disabled pseudo-classes

## Goal

Add bounded static matching for enabled and disabled HTML form controls.

## Plan and progress

- [x] Audit the existing form-control pseudo-class normalization and matching path.
- [x] Add colocated root `css_test.go` coverage for supported control types, both states, unsupported elements, and empty boolean attributes.
- [x] Normalize `:enabled` and `:disabled` as supported pseudo-classes.
- [x] Match the direct presence or absence of the `disabled` attribute on supported controls.
- [ ] Run focused/full tests, vet, and cross-platform CI for the exact implementation head.

## Matching contract and limitations

- Supported elements: `button`, `fieldset`, `input`, `optgroup`, `option`, `select`, and `textarea`.
- The current bounded implementation uses the element's own `disabled` attribute.
- Disabled-state inheritance from a disabled `fieldset` (including the first-`legend` exception), and propagation from a disabled parent `optgroup` to options, are not implemented yet. A disabled `select` does not independently make each option match `:disabled`.
- This is static HTML attribute matching; it does not model script-driven form state.
- All CSS selector regression tests remain together in root `css_test.go`.

## Verification

- Implementation commit: pending.
- Exact-head CI: pending. CI failures or queue delays do not block the next planned increment, but remain recorded until investigated.

## Implementation update

- Implementation commit: [`dcc0b7910ec16e749d13afd39fb2fa8db22c7b38`](https://github.com/jilieryuyi/go-headless/commit/dcc0b7910ec16e749d13afd39fb2fa8db22c7b38).
- Regression-test commit: [`624d06657b4d8c156ea3c81018e98cdd047eaacb`](https://github.com/jilieryuyi/go-headless/commit/624d06657b4d8c156ea3c81018e98cdd047eaacb).
- Roadmap and plan entries were added in subsequent documentation commits.
- The latest main head at this update is `b4de7168c6cfb57d9c816f763abbc9332458ddd4`.
- No Actions run was returned for the implementation or current documentation head at the time of checking. Combined commit status is empty; local execution is not available through the connected repository interface. Therefore tests/vet/CI remain unverified and this stage is not marked complete.
