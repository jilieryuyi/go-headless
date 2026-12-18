# Stage 241 — CSS required select placeholder option validity

## Goal

Treat a selected placeholder-label option as a missing value for a required single-select control, rather than marking the select valid merely because an option is selected.

## Plan and progress

- [x] Audit required-select validity after the disabled-optgroup correction.
- [x] Identify the remaining gap: any selected non-disabled option currently satisfies required, including an empty-valued first direct-child placeholder option.
- [x] Detect the placeholder-label option for a required single-select with display size one.
- [x] Add colocated css_test.go coverage for placeholder selection, later empty-valued options, and multiple/select-size exceptions.
- [x] Ubuntu and Windows full tests/vet passed in run 50290594757.
- [ ] macOS remains queued; bounded CSS fuzz run 50290594802 is in progress.

## Scope

- Static HTML select attributes and selected option state only.
- Implement only the placeholder-label condition needed for the bounded required-select matcher.
- Keep tests in root css_test.go.
- CI failures remain feedback and do not block subsequent increments.

## Commits

- Plan: 7bfe5f13022df34f411582bfc6daa2af6d42028a.
- Implementation: 3512df758912f48b3aee95cc9be753cce5560b5c.
- Tests: 635b1a151217bf2ca6149309e2b84a1055a3f080.
- Verification: pending.
