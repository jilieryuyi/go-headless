# Stage 165 — CSS whitespace token boundaries

## Goal

Use CSS whitespace (space, tab, LF, CR, FF) rather than Go's broader Unicode whitespace definition when tokenizing CSS grammar values and matching whitespace-separated tokens.

## Audit findings

- Class selector matching uses `strings.Fields` on the HTML `class` attribute.
- Attribute selector `~=` matching uses `strings.Fields`.
- Overflow keyword validation uses `strings.Fields`.
- Attribute selector suffix parsing uses `strings.Fields` for optional `i`/`s` flags.

These operations can incorrectly treat NBSP and other Unicode whitespace as CSS token separators.

## Plan

1. Add regressions for ordinary ASCII CSS whitespace and NBSP boundaries in class matching, `~=`, overflow validation, and attribute flags.
2. Reuse the existing `splitCSSWhitespace` helper to split only on CSS whitespace.
3. Keep CSS tests in root `css_test.go`; validate exact-head Go tests/vet and bounded Fuzz. CI is non-blocking.

## Progress

- [x] Audited all remaining `strings.Fields` uses in CSS parsing/matching.
- [ ] Add NBSP and ASCII whitespace regression tests in root `css_test.go`.
- [ ] Replace CSS token splitting with `splitCSSWhitespace` where the grammar requires CSS whitespace.
- [ ] Validate exact production head; record platform and Fuzz results.
