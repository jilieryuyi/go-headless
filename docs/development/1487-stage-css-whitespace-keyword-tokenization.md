# Stage 1487 — CSS whitespace tokenization for layout keywords

## Scope

Continue the CSS whitespace audit from Stage 1486 by ensuring that CSS keyword lists use CSS whitespace separators rather than Go's broader Unicode whitespace rules.

## Finding

The layout classifiers for multi-keyword `display` values and `contain` values used `strings.Fields` and `strings.TrimSpace`. Those helpers recognize Unicode whitespace such as NBSP, which is not a CSS whitespace separator. This could incorrectly accept malformed values such as `inline flow-root` or `layout paint` as valid keyword lists.

## Changes

- [x] Reuse the existing package-level `trimCSSWhitespace` and `splitCSSWhitespace` implementations from `css.go`; do not redeclare shared helpers in `layout.go`.
- [x] Keep layout's text-node-specific `isLayoutWhitespaceText` predicate local to `layout.go`.
- [x] Apply the helpers to atomic inline display, inline-level display, display BFC, and containment BFC classification.
- [x] Add tests proving CSS whitespace still separates keywords while NBSP neither separates nor trims them.
- [x] Keep regression tests in the existing `layout_test.go`; no new test file.

## Validation

- Reviewed the updated helper source and all four parser call sites through the current `main` branch.
- Local Go tests have not been run in this editing session; no passing result is claimed.
- CI results are intentionally ignored per the user's instruction.

## Status

Implementation and regression tests committed directly to `main`. A follow-up build failure caused by duplicate helper declarations in `layout.go` was fixed by deleting the duplicate definitions and reusing the shared `css.go` helpers. Source inspection confirms there are no remaining duplicate declarations. Local runtime validation remains pending.
