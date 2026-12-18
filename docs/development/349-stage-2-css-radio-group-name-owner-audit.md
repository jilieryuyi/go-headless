# Stage 349 — Radio-group name and Form Owner matching audit

## Goal

Audit radio-group partitioning by name, Form Owner, and tree root, including empty names and explicit Form Owner resolution. Identify missing coverage without repeating the existing disabled-member, duplicate-ID, nested-Fieldset, and external-peer tests.

## Plan and progress

- [x] Refresh main HEAD and confirm Stage 348 implementation and documentation are committed.
- [x] Review cssRadioFormOwner and isCSSRadioGroupIndeterminate.
- [x] Review Stage 338 ownership audit and current radio-group validity regressions.
- [x] Confirm exact Form Owner partitioning, duplicate Form ID behavior, disabled peers, and external Fieldset peers are already covered.
- [x] Identify a narrow missing assertion: radio names differing only by ASCII case must remain distinct groups.
- [x] Record a test-only follow-up in Stage 350; no production defect is confirmed.

## Findings

Radio group membership compares the name attribute as an exact string and partitions further by resolved Form Owner. Existing tests cover same-name grouping and owner isolation, but do not directly assert that names differing only in case do not satisfy each other's requiredness. The implementation's exact comparison is appropriate; a regression will pin this boundary.

## Status

AUDIT COMPLETE; NO CONFIRMED IMPLEMENTATION DEFECT; STAGE 350 TEST-ONLY FOLLOW-UP PLANNED.
