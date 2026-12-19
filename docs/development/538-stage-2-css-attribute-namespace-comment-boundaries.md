# Stage 538 — Comment boundaries in namespace-qualified attribute selectors

## Goal
Verify CSS comments adjacent to namespace separators in attribute selectors preserve qualified-name tokenization and namespace matching.

## Scope
- Cover comments between a namespace prefix and `|`, and between `|` and the local attribute name.
- Cover explicit empty, named, and wildcard namespace prefixes.
- Verify comments do not alter escaped literal pipes in attribute names.
- Exercise selector parsing, namespace binding resolution, and stylesheet cascade.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected existing qualified, wildcard, empty, and escaped-pipe attribute namespace tests.
- [ ] Add comment-aware namespace-qualified attribute selector regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 539.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
