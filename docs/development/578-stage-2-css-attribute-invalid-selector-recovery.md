# Stage 578 — Invalid attribute selector recovery

## Goal
Verify malformed attribute selectors are rejected safely without suppressing valid sibling selectors or later CSS rules.

## Scope
- Invalid/missing matcher values.
- Invalid attribute matching flags.
- Trailing garbage after quoted values.
- Mixed valid and invalid selector-list branches and subsequent stylesheet rules.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute-selector parser validation and recovery behavior.
- [x] Archived this plan before implementation.
- [ ] Add and validate malformed selector recovery cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 579.

## Acceptance
- Invalid attribute selectors do not become valid matches.
- Valid sibling selectors and later rules remain available.
- No partial malformed attribute selector is retained.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
