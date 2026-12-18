# Stage 299 — Duplicate IDs and empty explicit form owners

## Goal

Verify shared form-owner resolution when multiple elements share the referenced ID and when a control explicitly declares an empty `form` attribute. The first matching ID must determine ownership; an empty explicit value must not fall back to an ancestor form.

## Plan and progress

- [x] Audit all shared helper consumers: radio `:indeterminate`, required-radio validity, aggregate form validity, and `:default` submitter selection.
- [x] Confirm existing Stage 298 behavior for a first matching non-form ID.
- [x] Add colocated regression coverage for duplicate form IDs and empty explicit form values across the shared consumers.
- [ ] Run focused/full CGO-disabled Go tests and `go vet`.
- [ ] Record exact-head CI results independently; CI does not block Stage 300.

## Scope

Static document-tree ownership only. No runtime DOM mutation or form submission behavior is introduced.

## Status

PLAN ARCHIVED; REGRESSION TESTS COMMITTED. Local Go test/vet are not available in the current GitHub-only execution environment. CI status is pending; no success is claimed.
