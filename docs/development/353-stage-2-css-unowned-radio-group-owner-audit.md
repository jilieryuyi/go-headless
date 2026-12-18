# Stage 353 — Unowned radio-group membership and Form Owner isolation audit

## Goal

Audit the HTML radio-group rule that controls with no Form Owner can group with other unowned controls in the same tree, while remaining separate from same-name controls owned by a Form. Identify focused missing coverage without repeating the explicit-owner and name-case tests from Stages 350–352.

## Plan and progress

- [x] Refresh main HEAD and confirm Stages 349–352 are recorded.
- [x] Review cssRadioFormOwner and radio-group validity traversal.
- [x] Check existing tests: covered explicit Form Owner partitions, but no direct same-name unowned peer pairing was found.
- [x] Confirm implementation compares nil Form Owner pointers, allowing unowned controls to group with other unowned controls.
- [ ] Add a focused test proving same-name unowned radios share requiredness and checkedness.
- [ ] Add a same-name Form-owned radio proving a nil-owner radio cannot borrow its checkedness.
- [ ] Record findings and roadmap progress; no production change unless a defect appears.
- [ ] Record local validation availability and exact-head Actions; CI does not gate subsequent work.

## Status

AUDIT COMPLETE; TEST-ONLY COVERAGE GAP IDENTIFIED; IMPLEMENTATION NOT STARTED.
