# Stage 052 — Cross-style-element cascade ordering

## Goal

Lock down the cascade ordering when declarations originate from multiple embedded style elements, and verify the interaction between selector specificity, source order, importance, and inline styles.

## Findings

Inspection of `collectCSSRules` and `computeNodeStyle` confirmed:

- Embedded style elements are collected in document traversal order.
- Each parsed style sheet receives a base order after the previously collected rules.
- `applyCandidate` compares importance first, then specificity, then source order.
- Inline declarations use the same cascade candidate mechanism with a higher specificity value.

No production change was necessary for the tested cases; this stage adds regression coverage for the existing cascade behavior.

## Tests

Added `TestLayoutCSSCascadeAcrossStyleElementsAndInlineImportant` to `layout_test.go`.

The cases cover:

1. Later style elements overriding earlier equal-specificity declarations.
2. Later rules establishing a BFC when their value requires it.
3. Earlier higher-specificity selectors beating later lower-specificity selectors.
4. Stylesheet `!important` beating inline normal declarations.
5. Inline `!important` beating stylesheet `!important`.
6. Later important declarations winning across separate style elements.

The assertions use layout geometry to verify BFC containment versus parent/child margin collapse. Tests for the layout module remain consolidated in `layout_test.go`.

## Files

- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
