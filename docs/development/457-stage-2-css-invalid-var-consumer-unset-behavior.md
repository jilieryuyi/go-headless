# Stage 457 — Invalid var() consumers preserve inherited and initial values

## Goal

Verify that ordinary declarations invalidated at computed-value time retain the property's unset behavior: inherited computed values for inherited properties and initial values for non-inherited properties.

## Planned changes

- Audit the final ordinary-property substitution path in `computeNodeStyleCached`.
- Add a regression where a child `color: var(--missing)` remains inherited from its parent.
- Add a paired regression where a child `margin-left: var(--missing)` resolves to its initial value rather than inheriting the parent's margin.
- Verify a valid fallback overrides both inherited and initial defaults.
- Verify a higher-priority invalid declaration does not allow a lower-priority declaration to reappear.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 458.

## Progress

- [x] Audit `computeNodeStyleCached`: unresolved ordinary declarations are skipped, leaving inherited values or modeled initial values intact.
- [x] Add `TestCSSInvalidVarConsumerUsesUnsetBehavior` in root `css_test.go`, covering inherited `color`, non-inherited `margin-left`, valid fallbacks, and a higher-specificity invalid declaration overriding a lower-specificity valid declaration.
- [x] No implementation change indicated by the audit; current behavior matches the tested unset semantics.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `1b9af23687c473d8d7145f3a8f4fdbe6816c8ba8` checked; workflow runs: Go queued [50427570805](https://github.com/jilieryuyi/go-headless/actions/runs/50427570805); CSS has relative-selector fuzz queued [50427570844](https://github.com/jilieryuyi/go-headless/actions/runs/50427570844).

## Status

IMPLEMENTED; VALIDATION PENDING.
