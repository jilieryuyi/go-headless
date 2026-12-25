# Stage 458 — CSS custom-property cascade before computed-value invalidation

## Goal

Verify that the cascade selects the winning custom-property declaration before var() substitution, and that an invalid winning declaration falls back to inherited/initial custom-property behavior rather than exposing a lower-priority declaration.

## Planned changes

- Audit custom-property candidate selection in `computeNodeStyleCached` and `applyCandidate`.
- Add a specificity regression: a higher-specificity invalid custom-property declaration must not reveal a lower-specificity valid declaration; the effective value should inherit from the parent.
- Add an importance regression: an invalid `!important` custom-property declaration must beat a normal valid declaration, then become invalid at computed-value time and use the inherited value.
- Add a valid winning declaration control to ensure normal cascade selection remains intact.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 459.

## Progress

- [x] Audit `computeNodeStyleCached` and `applyCandidate`: custom-property candidates are cascaded first; only the winning declaration is then substituted and invalidated.
- [x] Add `TestCSSCustomPropertyCascadePrecedesComputedValueInvalidation` in root `css_test.go`, covering higher specificity, `!important`, inherited recovery, and a valid winning declaration.
- [x] No implementation change indicated by the audit; existing candidate selection precedes custom-property substitution.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `4df04253abb452c92b80e8439f7367926a3e8b25` checked; workflow runs: Go [50427638164](https://github.com/jilieryuyi/go-headless/actions/runs/50427638164) queued; CSS fuzz [50427638179](https://github.com/jilieryuyi/go-headless/actions/runs/50427638179) queued.

## Status

IMPLEMENTED; VALIDATION PENDING.
