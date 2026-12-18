# Stage 241 — CSS required select placeholder option validity

## Goal

Treat a selected placeholder-label option as a missing value for a required single-select control, rather than marking the select valid merely because an option is selected.

## Plan and progress

- [x] Audit required-select validity after the disabled-optgroup correction.
- [x] Identify the remaining gap: any selected non-disabled option currently satisfies required, including an empty-valued first direct-child placeholder option.
- [ ] Detect the placeholder-label option for a required single-select with display size one.
- [ ] Add colocated css_test.go coverage for placeholder selection, later empty-valued options, and multiple selects.
- [ ] Run focused/full tests and vet; record exact-head cross-platform CI.

## Scope

- Static HTML select attributes and selected option state only.
- Implement only the placeholder-label condition needed for the bounded required-select matcher.
- Keep tests in root css_test.go.
- CI failures remain feedback and do not block subsequent increments.

## Commits

- Plan: pending.
- Implementation/tests: pending.
- Verification: pending.
