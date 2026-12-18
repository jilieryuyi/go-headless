# Stage 295 — Default submit button type applicability

## Goal

Cover the HTML default submit button candidate rules used by `:default`: button elements with missing, empty, or invalid type values use the submit state; explicit `button` and `reset` values do not. Input submit/image controls remain the only input candidates, and the first candidate is resolved per form owner.

## Plan and progress

- [x] Audit `:default`, `isCSSSubmitButton`, and first-submitter form-owner resolution.
- [x] Confirm existing coverage for disabled first submitters, external form owners, and first-candidate ordering.
- [x] Add a colocated applicability matrix to `css_default_state_test.go` for button type fallback and input type boundaries.
- [ ] Run focused and full CGO-disabled Go tests and `go vet`.
- [ ] Record exact-head cross-platform CI results independently; CI does not block the next increment.

## Scope

Static HTML attributes only. Script-driven changes to button type, form ownership, and form submission behavior are out of scope. Tests remain beside the CSS default/checked state implementation.

## Status

PLAN ARCHIVED; COLOCATED REGRESSION TEST COMMITTED. Local test/vet and exact-head CI validation remain pending. No CI success is claimed.
