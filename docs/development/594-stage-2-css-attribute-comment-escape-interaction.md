# Stage 594 — Attribute comment/escape interaction

## Goal
Verify comment removal and CSS escape parsing compose safely in attribute selectors without repairing malformed tokens or corrupting valid escaped identifiers.

## Scope
- Comments adjacent to attribute operators and quoted values.
- Comments adjacent to escaped delimiters and namespace separators.
- Invalid token sequences must remain invalid after comment removal.
- Keep tests in root `css_test.go`; production changes require a demonstrated conformance defect.

## Progress
- [x] Reviewed comment removal and escape termination in attribute selector parsing.
- [x] Archived this plan before implementation.
- [ ] Add and validate comment/escape interaction cases.
- [ ] Fix parser behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 595.

## Acceptance
- Comments are removed only when they are actual CSS comments.
- Escaped delimiters remain part of the identifier/value.
- Comment stripping does not convert malformed selectors into valid selectors.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
