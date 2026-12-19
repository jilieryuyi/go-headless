# Stage 577 — Attribute operator Unicode semantics

## Goal
Verify all CSS attribute matching operators behave consistently with Unicode values and optional matching flags.

## Scope
- `~=` token, `|=` language-prefix, `^=` prefix, `$=` suffix, and `*=` substring operators.
- Unicode values under ASCII-insensitive `i` and case-sensitive `s` matching.
- Empty token/substring edge cases retain existing semantics.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute matching operators and empty-value handling.
- [x] Archived this plan before implementation.
- [ ] Add and validate operator/Unicode cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 578.

## Acceptance
- Each operator matches its intended Unicode value semantics.
- `i` folds ASCII only; `s` remains exact.
- Empty edge cases remain consistent with the supported selector grammar.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
