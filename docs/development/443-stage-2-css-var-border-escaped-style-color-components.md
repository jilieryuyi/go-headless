# Stage 443 — CSS variable-backed border escaped style/color components

## Goal

Ensure escaped border-style and named-color identifiers remain non-width components while a real width token is extracted from border shorthand, including after custom-property and fallback substitution.

## Planned changes

- Cover escaped style identifiers before and after the width token.
- Cover escaped named-color identifiers before and after the width token.
- Verify escaped style/color-only values do not synthesize border-width longhands.
- Exercise direct values, custom properties, and nested fallback substitution.
- Preserve the original authored width token and shorthand cascade metadata.
- Keep tests in root `css_test.go`; change `css.go` only if tests demonstrate a defect.
- CI does not block Stage 444.

## Progress

- [x] Audit current width classifier: it decodes CSS identifiers and only accepts named widths or supported lengths.
- [x] Add `TestCSSVarBorderShorthandEscapedStyleAndColorComponents` in root `css_test.go`.
- [x] Cover escaped style/color tokens before and after widths, custom-property substitution, nested fallback, and style/color-only values without a width.
- [x] No `css.go` change was justified: escaped identifiers are decoded for width classification, and the classifier accepts only supported width keywords/dimensions.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI and CSS fuzz: [Go 50425252342](https://github.com/jilieryuyi/go-headless/actions/runs/50425252342) queued; [CSS has relative-selector fuzz 50425252292](https://github.com/jilieryuyi/go-headless/actions/runs/50425252292) queued for test commit `7da0e7f2aebe9afc0444f10eecf1072153941d93`. CI does not block Stage 444.

## Status

IMPLEMENTED; VALIDATION PENDING.
