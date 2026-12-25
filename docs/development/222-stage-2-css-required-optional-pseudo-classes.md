# Stage 222 — CSS :required and :optional pseudo-classes

## Goal

Support the static required/optional state of the core HTML form controls.

## Plan and progress

- [x] Audit the existing structural pseudo-class normalization and matching.
- [x] Add root `css_test.go` tests for required controls, optional controls, unsupported elements, and empty boolean attributes.
- [x] Normalize `:required` and `:optional` as supported pseudo-classes.
- [x] Match `input`, `select`, and `textarea` based on the presence of the `required` attribute.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Matching contract

- `:required` matches `input`, `select`, and `textarea` elements with a `required` attribute.
- `:optional` matches those same control types without a `required` attribute.
- Other elements never match either pseudo-class.
- The implementation models static HTML attributes only; it does not infer runtime form validity or disabled/readonly state.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.


## Implementation update

- Added `:required` and `:optional` to the supported structural pseudo-class normalization list.
- Both pseudo-classes apply only to `input`, `select`, and `textarea`.
- Matching uses presence of the `required` attribute, including an empty boolean attribute value.
- Added one test in root `css_test.go` covering required/optional input, select, textarea, and unsupported elements.
- Test commit: `5fd1aad4887a32b725fd02240d2b802aa25df12a`.
- Implementation commit: `a0bfc461da653b152f9174802add95fc3a66eccb`.
- Exact implementation-head Go CI run [50285777682](https://github.com/jilieryuyi/go-headless/actions/runs/50285777682): Ubuntu tests/vet passed; Windows tests/vet passed; macOS remains queued.

## Latest validation update

- A follow-up CI run on the latest documentation head `997c240f1e6e9887efc41d9a4ff423967e1da248` (same Stage 222 implementation tree) passed full tests and vet on Ubuntu and Windows in [run 50286027919](https://github.com/jilieryuyi/go-headless/actions/runs/50286027919).
- macOS remained queued at the latest check; Stage 222 is therefore still awaiting complete three-platform verification.
- Work proceeded to Stage 223 while macOS remained queued, per the repository's CI non-blocking policy.
