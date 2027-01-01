# Stage 302 — Constraint-validation readonly boundary consistency

## Goal

Keep constraint-validation candidacy aligned with HTML readonly applicability, and remove contradictory regression expectations left behind by the Stage 301 behavior correction.

## Plan and progress

- [x] Audit readonly applicability and required applicability helpers.
- [x] Find a stale test that still expected readonly on range, color, and checkbox inputs to bar constraint validation.
- [x] Correct the colocated test: readonly date/number inputs remain barred; readonly range/color/checkbox remain candidates; required checkbox remains invalid while range/color ignore required.
- [x] Remove the duplicate Stage 301 entry from the persistent roadmap.
- [ ] Run focused/full Go tests and vet when a checked-out Go workspace is available.
- [ ] Record exact-head CI results independently; CI does not block Stage 303.

## Findings

The Stage 301 implementation correctly uses `isCSSInputReadonlyApplicable`. However, an older test still classified `range`, `color`, and `checkbox` as barred solely because they carried a readonly attribute. That expectation contradicted the HTML readonly applicability boundary and the newer Stage 301 regression test. The stale test is now corrected; no implementation change was needed.

## Status

REGRESSION EXPECTATIONS ALIGNED AND ROADMAP DEDUPLICATED. Local tests/vet were not run because this GitHub-only execution environment has no checked-out Go workspace. CI status is tracked separately and does not gate Stage 303.
