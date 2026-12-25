# Stage 840 — Metadata-driven Test262 case scheduling

**Status: metadata-driven scheduler and regression tests committed; execution pending**

## Goal

Turn parsed Test262 files into explicit scheduling records before attempting execution. Preserve stable IDs, source bodies, metadata and expected-negative requirements. Distinguish explicitly excluded cases (SKIP) from unmet engine/harness requirements (UNSUPPORTED).

## Work items

- [x] Define stable case statuses: READY, SKIP, UNSUPPORTED, PASS, FAIL.
- [x] Add deterministic scheduling for one Test262 source using parsed frontmatter.
- [x] Support explicit case-ID and feature exclusions with mandatory reasons.
- [x] Preserve negative phase/type on scheduled cases without claiming the expected error has been verified.
- [x] Add tests for ready, skip, unsupported, empty skip reason, and non-execution behavior.
- [x] Document that READY means eligible for a future executor, not passed conformance.

## Implemented files

- `js/test262_scheduler.go` — deterministic single-case scheduling.
- `js/test262_scheduler_test.go` — READY, SKIP, UNSUPPORTED and status-boundary tests.
- `js/test262/README.md` — scheduling semantics and result-state boundary.

## Constraints

- Do not execute arbitrary Test262 source in this stage.
- Do not map unsupported requirements to SKIP; retain UNSUPPORTED.
- Explicit exclusions require non-empty reasons.
- PASS and FAIL are reserved for a future executor and must never be assigned by scheduling alone.
- Keep implementation and tests together in js/.
