# Stage 340 — Number and Range constraint-validity interaction matrix

## Goal

Audit numeric constraint coverage and add a targeted regression for any missing interaction among min/max bounds, step mismatch, `step=any`, default step behavior, and aggregate Form / Fieldset validity. Preserve the existing numeric validity test module.

## Plan and progress

- [x] Refresh main HEAD and confirm Stage 339 Select audit outcome.
- [ ] Inventory number/range tests for bounds, step base, sanitization, disabled/readonly barriers, and aggregates.
- [ ] Identify a concrete uncovered numeric validity combination.
- [ ] Add a focused regression in `css_validity_container_test.go` only if the gap is real.
- [ ] Verify `step=any`, invalid step fallback, min-based step base, and bound failures remain independent.
- [ ] Verify aggregate validity follows eligible numeric controls and ignores barred controls.
- [ ] Update the stage record and roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 341.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
