# Stage 426 — CSS variable-backed border shorthand expansion boundaries

## Goal

Audit the supported `border` shorthand width extraction when custom properties are substituted, ensuring unrelated tokens and invalid values do not produce incorrect border-width longhands.

## Planned changes

- Test variable-backed border shorthand with a supported width token mixed with style/color tokens.
- Test a substituted value with no width token and confirm no border-width expansion occurs.
- Test invalid multi-width ambiguity and preserve current documented subset behavior.
- Keep tests in root `css_test.go`; change implementation only for a demonstrated defect.
- Track Go CI and CSS fuzz independently. CI does not block Stage 427.

## Progress

- [x] Stages 423–425 validated box-model shorthand component counts, pre-expansion invalidation, and cascade metadata.
- [x] Add `TestCSSVarBorderShorthandExpandsOnlyUnambiguousWidth` in root `css_test.go` (`69f883f`), covering a valid mixed style/width/color value, no-width value, and ambiguous two-width value.
- [x] Reproduced that the border shorthand expansion selected the first width-like component and ignored a second one, producing a misleading `border-*-width` result.
- [x] Update `expandCSSDeclaration` to expand border widths only when exactly one width-like component is present; zero or multiple matches do not produce width longhands (`802af81`).
- [ ] Go CI [50422601173](https://github.com/jilieryuyi/go-headless/actions/runs/50422601173) and CSS fuzz [50422601105](https://github.com/jilieryuyi/go-headless/actions/runs/50422601105) are queued for implementation commit `802af81`. Local Go tests/vet have not been run. CI does not block Stage 427.

## Status

IMPLEMENTED; VALIDATION PENDING.
