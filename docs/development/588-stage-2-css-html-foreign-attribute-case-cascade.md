# Stage 588 — HTML/foreign attribute case cascade

## Goal
Verify attribute-name case matching differs correctly between HTML elements and foreign-content SVG/MathML elements, including cascade resolution.

## Scope
- HTML unqualified attribute selectors with mixed-case source names.
- SVG and MathML unqualified attribute selectors with case-sensitive names.
- Competing declarations to prove only the correct case variant wins.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed existing HTML versus foreign-content attribute case handling.
- [x] Archived this plan before implementation.
- [ ] Add and validate cross-namespace case cascade cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 589.

## Acceptance
- HTML attribute names match case-insensitively where appropriate.
- SVG/MathML attribute names remain case-sensitive.
- Cascade winners reflect the correctly matched selectors.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
