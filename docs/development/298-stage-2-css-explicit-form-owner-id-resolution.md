# Stage 298 — Explicit form-owner ID resolution

## Goal

Correct explicit `form="id"` owner lookup to honor the first element in tree order whose ID matches, then require that element to be a form. Do not skip an earlier non-form element with the same ID.

## Plan and progress

- [x] Audit shared `cssRadioFormOwner` use by radio-group state and default submitter detection.
- [x] Identify the first-matching-ID/non-form collision as an ownership edge case.
- [x] Add regression coverage for radio `:indeterminate` and submit-button `:default`.
- [x] Correct the shared owner resolver.
- [ ] Run focused/full CGO-disabled Go tests and `go vet` (not available in the current GitHub-only execution environment).
- [ ] Record exact-head CI results independently; CI does not block Stage 299.

## Scope

Explicit form-owner resolution within the parsed document tree. Preserve ancestor form ownership for controls without a `form` attribute. No changes to unrelated form validation rules.

## Status

PLAN ARCHIVED; IMPLEMENTATION AND COLOCATED TESTS COMMITTED. Local Go test/vet were not run because this execution has GitHub repository API access but no checked-out Go workspace. Exact-head CI is queued; no success is claimed.
