# Stage 557 — Nested forgiving and unforgiving lists inside :has()

## Goal
Verify nested selector-list error handling composes correctly inside forgiving `:has()` relative-selector lists: forgiving `:is()` branches survive, while invalid `:not()` arguments invalidate only their containing relative branch.

## Scope
- Verify an invalid nested `:is()` branch is discarded while its valid alternative remains matchable.
- Verify `:not()` remains unforgiving when one of its argument branches is invalid.
- Verify an invalid `:not()` relative branch is discarded when another `:has()` branch is valid.
- Verify empty comma branches and comments do not invalidate neighboring valid relative branches.
- Keep CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `parseSelectorList`, `parseCSSUnforgivingSelectorList`, and `splitCSS` comment handling.
- [ ] Add nested `:is()` / `:not()` composition tests.
- [ ] Add empty-branch and comment recovery tests.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 558 regardless of CI queue/failure.

## Acceptance
- Nested forgiving `:is()` retains valid alternatives.
- Invalid `:not()` lists do not become permissive matches.
- Invalid or empty `:has()` branches do not poison valid neighboring branches.

## Status
PLANNED.
