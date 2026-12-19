# Stage 706 — Case-sensitive XML xml:lang attribute identity

**Status: PLANNED**

## Context

Stage 705 made HTML `lang` precedence over `xml:lang` deterministic. A follow-up audit of `matchesCSSLanguage` found that namespaced XML language attributes are still recognized with an ASCII case-insensitive local-name comparison. XML attribute names are case-sensitive, so `xml:Lang` must not be treated as `xml:lang`. The HTML no-namespace spelling fallback remains governed by HTML attribute-name rules.

## Scope and acceptance criteria

- [ ] Verify namespaced XML `lang` matches and namespaced `Lang` does not.
- [ ] Verify HTML no-namespace `lang` / literal `xml:lang` behavior remains unchanged.
- [ ] Verify an unrecognized case-variant XML attribute does not suppress ancestor language inheritance.
- [ ] Verify a valid nearest `xml:lang` declaration still overrides more distant declarations.
- [ ] Cover direct and functional `:lang()` matching, specificity, cascade, and serialization.
- [ ] Keep all CSS tests in root `css_test.go`; modify production only for reproduced failures.
- [ ] Track Go test/vet and CSS fuzz independently; CI delay does not block further work.

## Implementation plan

1. Audit XML language-attribute matching in `matchesCSSLanguage`.
2. Add manually constructed nodes with `xml` namespace local-name case variants.
3. Add HTML no-namespace compatibility and inheritance controls.
4. Apply exact local-name matching for namespaced XML `lang` if reproduced.
5. Record commits and CI outcomes in this file, the total plan, and roadmap.

## Progress

- [x] Stage recorded before implementation.
- [x] Added `TestCSSXMLLangLocalNameIsCaseSensitive` in root `css_test.go` (test commit `4b841b63e8998c1d5895cf7f298523715e72a163`).
- [x] Reproduced case-folding of namespaced XML `Lang`; changed the `xml` namespace local-name comparison to exact `lang`, retaining HTML no-namespace fallback behavior (fix commit `d42bc6e5e38f8fc80e45b4e954eda42069e58a35`).
- [x] Go test/vet run `50472797219` passed on Ubuntu, macOS, and Windows.
- [ ] CSS relative-selector fuzz run `50472797197` remains in progress.
- [ ] Stage accepted.
