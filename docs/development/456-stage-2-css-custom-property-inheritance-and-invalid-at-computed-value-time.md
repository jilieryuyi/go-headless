# Stage 456 — CSS custom-property inheritance after computed-value invalidation

## Goal

Verify that custom properties inherit their parent's computed value when a local declaration becomes invalid at computed-value time, and that explicit CSS-wide keywords retain their distinct inheritance/reset behavior.

## Planned changes

- Audit the order in `computeNodeStyleCached`: inherited custom-property snapshot, local custom declaration cascade, variable substitution, and restoration on invalid computed values.
- Add a parent/child/grandchild regression where a child custom-property declaration references a missing variable without fallback; the child must inherit the parent's computed custom-property value and descendants must consume it.
- Add a sibling control where a local custom-property declaration has a valid fallback and therefore overrides the inherited value.
- Cover explicit `inherit`, `unset`, and `initial` on custom properties to distinguish inherited values from the guaranteed-invalid initial value.
- Cover a parent custom property whose own value is invalid, ensuring descendants do not accidentally inherit its raw unresolved declaration.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 457.

## Progress

- [x] Audit `computeNodeStyleCached`: inherited custom properties are snapshotted before local declarations; unresolved local custom-property values restore the inherited computed value, or become absent when no inherited value exists.
- [x] Add `TestCSSCustomPropertyInheritanceAfterComputedValueInvalidation` in root `css_test.go`, covering invalid local declarations across descendants, valid fallback override, explicit `inherit`/`unset`/`initial`, and a child of an invalid parent.
- [x] No implementation change indicated by static audit; existing snapshot/restore logic matches the tested scenarios.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `9b5af033c8940265b93fc43706cd6a91f42cb3e1` checked; workflow runs: CSS has relative-selector fuzz queued [50427494451](https://github.com/jilieryuyi/go-headless/actions/runs/50427494451); Go queued [50427494419](https://github.com/jilieryuyi/go-headless/actions/runs/50427494419).

## Status

IMPLEMENTED; VALIDATION PENDING.
