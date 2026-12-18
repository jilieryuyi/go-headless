# Stage 270 — Required attribute applicability for range/color inputs

## Goal

Correct static `:required` / `:optional` matching and constraint validity for input types that do not support the HTML `required` attribute.

## Plan and progress

- [x] Audit `isCSSRequiredAttributeApplicable`; `range` and `color` currently fall through as applicable.
- [ ] Exclude range and color from required/optional pseudo-class applicability.
- [ ] Ensure required attributes on those types do not invalidate them.
- [ ] Add colocated tests in `css_validity_container_test.go` while preserving number/checkbox/radio behavior.
- [x] Exact-head run [50302981195](https://github.com/jilieryuyi/go-headless/actions/runs/50302981195): Ubuntu and Windows full tests and vet passed.
- [ ] macOS job remains queued at last check.

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Excluded `range` and `color` from `isCSSRequiredAttributeApplicable`.
- [x] Guarded static missing-value checks with required-attribute applicability so these attributes no longer invalidate those controls.
- [x] Added colocated regressions comparing range/color with number, checkbox, and radio controls in `css_validity_container_test.go`.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [f2848892a530a59b708cb2b79d324b40ef92d993](https://github.com/jilieryuyi/go-headless/commit/f2848892a530a59b708cb2b79d324b40ef92d993).
Test commit: [c58b3cbb5210f23e18386de766e3f645504341b8](https://github.com/jilieryuyi/go-headless/commit/c58b3cbb5210f23e18386de766e3f645504341b8).

## CI diagnosis and correction

The first run [50302840032](https://github.com/jilieryuyi/go-headless/actions/runs/50302840032) showed the implementation correctly made `range` and `color` neither required nor optional, but the initial test incorrectly expected `:optional`. The HTML Standard defines `:optional` for input types to which `required` applies and which are not required; range/color support neither pseudo-class. Corrected the regression to assert neither `:required` nor `:optional` matches, while both controls remain valid.

- [x] Correct the test expectation to match the HTML pseudo-class definitions.
- [ ] Re-run exact-head tests, vet, and cross-platform CI.

Correction commit: [aa21552e9722933151dacf9571b850c7a5fd7392](https://github.com/jilieryuyi/go-headless/commit/aa21552e9722933151dacf9571b850c7a5fd7392).
