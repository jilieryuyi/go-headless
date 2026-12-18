# Stage 296 — Radio-group indeterminate state isolation

## Goal

Strengthen `:indeterminate` radio-group coverage for exact name matching and checked-state semantics. Radio groups are separated by form owner and use a non-empty, case-sensitive name; a checked radio remains checked for group-state purposes even when disabled. Input type matching is ASCII case-insensitive.

## Plan and progress

- [x] Audit `isCSSRadioGroupIndeterminate` and existing form-owner regression tests.
- [x] Identify uncovered boundaries: case-sensitive names, whitespace-only non-empty names, uppercase radio type, and disabled checked members.
- [x] Add a colocated regression matrix in `css_checked_state_test.go`.
- [ ] Run focused and full CGO-disabled Go tests and `go vet` (not available in the current GitHub-only execution environment).
- [ ] Record exact-head cross-platform CI results independently; CI does not block Stage 297.

## Scope

Static markup attributes only. Runtime checkedness changes and browser interaction are out of scope. Tests remain beside the checked/indeterminate CSS matcher coverage.

## Status

PLAN ARCHIVED; COLOCATED REGRESSION TEST COMMITTED. Local test/vet were not run because this execution has repository API access but no checked-out Go workspace. Exact-head CI is queued; no CI success is claimed.
