# Stage 520 — Escaped delimiters in nested selector-list parsing

## Goal
Exercise comma and combinator delimiters that occur inside escaped identifiers, quoted attribute values, and nested functional selector lists.

## Scope
- Verify escaped commas in identifiers do not split top-level selector lists.
- Verify commas in nested :is()/:not() argument lists do not split outer lists.
- Verify escaped quotes and escaped commas compose within attribute values.
- Verify following valid outer branches remain independently parseable.
- Keep tests beside CSS implementation in root css_test.go.
- Modify production code only if a focused regression demonstrates incorrect behavior.

## Status
IMPLEMENTED; VALIDATION PENDING.

- [x] Added escaped identifier comma boundary coverage (`#foo\\,bar`).
- [x] Added nested `:is()` and `:not()` selector-list comma boundary cases.
- [x] Added an escaped-quote attribute value containing a comma inside nested `:is()`.
- [x] Asserted both `splitCSS` branch boundaries and top-level selector count.
- [x] No production-code change was justified by the current tests.
- [ ] Record CI jobs for exact test commit `3bd288d4ed5ebad52c009b7005c08ad8eec1c780`; workflow run lookup did not yet return a run.
