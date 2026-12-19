# Stage 571 — `:has()` comment forgiving recovery

## Goal
Verify comments containing selector-like delimiters do not interfere with forgiving relative-selector list parsing or recovery.

## Scope
- Comment-contained commas, parentheses, and invalid pseudo-like fragments are ignored while valid sibling branches remain available.
- Unterminated comments in a relative selector fail safely without exposing a partial valid branch.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed forgiving relative-selector recovery and comment handling in selector tokenization.
- [x] Archived this plan before implementation.
- [ ] Add and validate branch-recovery and malformed-comment cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 572.

## Acceptance
- Valid relative branches survive comments containing fake separators and pseudo fragments.
- Unterminated comments invalidate the affected selector safely.
- No partial malformed branch is retained.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
