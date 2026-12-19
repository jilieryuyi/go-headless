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
- [ ] Add direct, custom-property, and fallback regression matrix for escaped style/color components.
- [ ] Fix any demonstrated classification gap.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
