# Stage 840 — Metadata-driven Test262 case scheduling

**Status: plan recorded; scheduler implementation in progress**

## Goal

Turn parsed Test262 files into explicit scheduling records before attempting execution. Preserve stable IDs, source bodies, metadata and expected-negative requirements. Distinguish explicitly excluded cases (SKIP) from unmet engine/harness requirements (UNSUPPORTED).

## Work items

- [ ] Define stable case statuses: READY, SKIP, UNSUPPORTED, PASS, FAIL.
- [ ] Add deterministic scheduling for one Test262 source using parsed frontmatter.
- [ ] Support explicit case-ID and feature exclusions with mandatory reasons.
- [ ] Preserve negative phase/type on scheduled cases without claiming the expected error has been verified.
- [ ] Add tests for ready, skip, unsupported, and malformed source cases.
- [ ] Document that READY means eligible for a future executor, not passed conformance.

## Constraints

- Do not execute arbitrary Test262 source in this stage.
- Do not map unsupported requirements to SKIP; retain UNSUPPORTED.
- Explicit exclusions require non-empty reasons.
- PASS and FAIL are reserved for a future executor and must never be assigned by scheduling alone.
- Keep implementation and tests together in js/.
