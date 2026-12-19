# Stage 576 — Attribute Unicode case matching

## Goal
Verify the CSS attribute selector `i` flag performs ASCII-only case folding and does not collapse distinct non-ASCII values.

## Scope
- ASCII letters inside values containing non-ASCII characters.
- Non-ASCII case distinctions under `i`, `s`, and default matching.
- Escaped Unicode string content.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute matching and ASCII-insensitive comparison behavior.
- [x] Archived this plan before implementation.
- [ ] Add and validate Unicode case-matching cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 577.

## Acceptance
- `i` folds ASCII letters while preserving non-ASCII distinctions.
- `s` and default matching remain exact.
- CSS Unicode escapes decode to the intended string value.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
