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
- [x] Added NBSP and ASCII whitespace regressions for class matching, attribute `~=`, overflow values, and attribute flags in root `css_test.go` (test commit `910bd525`).
- [x] Replaced all five remaining `strings.Fields` tokenization sites in `css.go` with the existing `splitCSSWhitespace` helper (production commit `2bce332b`).
- [x] Ubuntu and Windows Go tests/vet passed on exact production head `2bce332b` in run `50256910590`.
- [ ] macOS remains queued in `50256910590`.
- [x] Bounded CSS Fuzz passed on exact production head in run `50256910631`. CI does not block the next increment.
