# Stage 045 — Overflow-axis BFC semantics

## Goal

Verify that BFC detection respects the independent overflow axes and distinguishes `clip` from the BFC-establishing overflow values.

## Scope

This is a regression-coverage stage. The implementation already checks `overflow`, `overflow-x`, and `overflow-y` for supported BFC-establishing values. The new fixtures protect that behavior and make the `clip` exception explicit.

## Regression coverage

Added one table-driven test to `layout_test.go`:

- `overflow: hidden` and `overflow: auto` establish a BFC.
- `overflow-x: hidden; overflow-y: visible` establishes a BFC.
- `overflow-x: visible; overflow-y: auto` establishes a BFC.
- `overflow-x: clip; overflow-y: auto` establishes a BFC because the non-visible/non-clip axis is present.
- `overflow: clip` does not establish a BFC.
- `overflow-x: clip; overflow-y: visible` and the reversed pair do not establish a BFC.

Each fixture checks actual parent and child geometry. BFC cases retain the child's top margin inside the parent content height; clip-only cases allow the parent/first-child top margins to collapse.

## Files

- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

All layout tests remain colocated in `layout_test.go`.

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

Stage 044 exact-head CI passed test and vet on Ubuntu and Windows; macOS was still queued at the time Stage 045 began. No local test execution is claimed.
