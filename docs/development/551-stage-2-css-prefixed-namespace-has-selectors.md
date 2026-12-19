# Stage 551 — Explicit namespace prefixes in :has() relative selectors

## Goal
Verify explicit namespace prefix resolution remains exact and stable inside `:has()` relative selector lists, including nested functional arguments and unresolved prefixes.

## Scope
- Cover a prefixed type selector in direct-child and descendant relative selectors.
- Cover a prefixed attribute selector inside a nested functional selector argument.
- Verify an undeclared or case-mismatched prefix does not match.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Reviewed namespace propagation into `:has()` candidates and compound matching.
- [ ] Add explicit prefix type and attribute selector cases.
- [ ] Add undeclared/case-mismatched prefix negative cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 552 regardless of CI queue/failure.

## Acceptance
- Declared prefixes resolve correctly inside `:has()` relative selectors.
- Prefix lookup remains case-sensitive in nested functional arguments.
- Unresolved prefixes never match by accidental fallback.

## Status
PLANNED.
