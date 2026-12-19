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
PLANNED.

- [ ] Add escaped identifier comma boundary tests.
- [ ] Add nested forgiving/unforgiving selector-list boundary tests.
- [ ] Add combined escaped quote/comma attribute cases.
- [ ] Record CI status for the exact test commit.
