# Stage 276 — `:valid` applicability for controls barred from constraint validation

## Goal

Align the CSS validity pseudo-classes with the HTML definition: `:valid` matches candidates for constraint validation that satisfy their constraints; `:invalid` matches candidates that fail them. Controls barred from constraint validation match neither pseudo-class. This is distinct from candidate controls that have no constraints, which are valid.

## Plan and progress

- [x] Audit found `isCSSPseudoClassMatch` returns `:valid` for non-candidate form controls, contrary to the candidate-only definition.
- [ ] Return false for both pseudo-classes when a form control is barred from constraint validation.
- [ ] Preserve aggregate form/fieldset behavior and candidate controls with no constraints.
- [ ] Add colocated tests for disabled, readonly, hidden, datalist, and first-legend cases.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards references

- [HTML Standard — `:valid` and `:invalid`](https://html.spec.whatwg.org/multipage/semantics-other.html#selector-valid).
- [Selectors Level 4 — validity pseudo-classes](https://drafts.csswg.org/selectors-4/#validity-pseudos).

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Changed `:valid` / `:invalid` matching to require constraint-validation candidacy; all barred controls now match neither pseudo-class.
- [x] Preserved aggregate form/fieldset validity evaluation.
- [x] Preserved `:valid` for enabled candidate controls without constraints.
- [x] Updated disabled-fieldset and first-legend regression expectations.
- [x] Added colocated tests for readonly, hidden, button-like, and non-applicable readonly-on-range controls; existing datalist descendant tests remain in place.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [01960335c871027fc5fab45c6fadfccaf59d1e60](https://github.com/jilieryuyi/go-headless/commit/01960335c871027fc5fab45c6fadfccaf59d1e60).
Test commit: [6fe0bd2f03345a4d4054f3c234db8b9d3f29a67c](https://github.com/jilieryuyi/go-headless/commit/6fe0bd2f03345a4d4054f3c234db8b9d3f29a67c).

## CI diagnosis and correction

The first exact-head run [50305247120](https://github.com/jilieryuyi/go-headless/actions/runs/50305247120) failed because legacy tests expected disabled, readonly, and hidden controls to match `:valid`. The HTML Standard defines `:valid` and `:invalid` for constraint-validation candidates only; barred controls match neither. Updated the older expectations in `css_radio_validity_test.go`, `css_test.go`, and `css_validity_container_test.go` while preserving form/fieldset aggregate behavior.

- [x] Update legacy disabled/readonly/hidden control assertions to expect neither validity pseudo-class.
- [ ] Re-run exact-head full tests, vet, and cross-platform CI.

Correction commits: [9b8280bbf06e79003f21c50beee4ad9f8d1d45b9](https://github.com/jilieryuyi/go-headless/commit/9b8280bbf06e79003f21c50beee4ad9f8d1d45b9), [a0392361212bfa5d1f6df7e4f948b4d8e1db1207](https://github.com/jilieryuyi/go-headless/commit/a0392361212bfa5d1f6df7e4f948b4d8e1db1207), [35a9fe5b9b051b5461e4d409cdfcee06a98ade56](https://github.com/jilieryuyi/go-headless/commit/35a9fe5b9b051b5461e4d409cdfcee06a98ade56).

A follow-up CI run [50305408573](https://github.com/jilieryuyi/go-headless/actions/runs/50305408573) exposed a test-assertion mistake: `:not(:valid)` should match a barred control precisely because the control matches neither `:valid` nor `:invalid`. Removed those incorrect negative assertions; direct checks now verify that neither positive validity pseudo-class matches. This does not change the implementation.

- [x] Correct the `:not(:valid)` regression assertions in all colocated CSS test files.
- [ ] Re-run exact-head tests and vet across platforms.

Assertion correction commits: [fadd550f174ca74a853967107f1f7c8762ae478e](https://github.com/jilieryuyi/go-headless/commit/fadd550f174ca74a853967107f1f7c8762ae478e), [024fc0a9041405e72d3d3f9138de8d6d9449a76e](https://github.com/jilieryuyi/go-headless/commit/024fc0a9041405e72d3d3f9138de8d6d9449a76e), [539c5664d1fb0285e5596d6bd5ef7392467a649a](https://github.com/jilieryuyi/go-headless/commit/539c5664d1fb0285e5596d6bd5ef7392467a649a).

## CI update

- [x] Corrected exact-head run [50305600825](https://github.com/jilieryuyi/go-headless/actions/runs/50305600825): Ubuntu and Windows full tests and vet passed after updating the barred-control expectations.
- [ ] macOS remained queued at last check.
