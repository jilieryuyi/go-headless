# Stage 707 — Namespace-aware :lang() attribute-name matching

**Status: IMPLEMENTED — CI verification in progress**

## Context

Stages 705–706 established HTML `lang` precedence and exact XML `xml:lang` local-name matching. A remaining boundary needs verification: the current matcher applies HTML ASCII case-insensitive matching to every no-namespace `lang` attribute, even when the element itself is in a foreign namespace (for example SVG). HTML element attribute names are ASCII case-insensitive, while foreign/XML element attribute names are case-sensitive. This stage adds explicit foreign-element fixtures and preserves HTML behavior.

## Scope and acceptance criteria

- [ ] Verify HTML/no-namespace elements continue matching no-namespace `LANG` case-insensitively.
- [ ] Verify foreign-namespace elements match no-namespace `lang` exactly and reject `Lang` / `LANG`.
- [ ] Verify namespaced `xml:lang` remains exact on foreign elements.
- [ ] Verify foreign-element case variants do not suppress valid ancestor language inheritance.
- [ ] Verify HTML `lang` precedence over `xml:lang` and explicit-empty behavior remain unchanged.
- [ ] Cover direct and functional `:lang()`, specificity, cascade, and serialization; an additional `:where()` inheritance/cascade/round-trip regression was added in commit `dff5b7af72e79c969da835fac425a27ec4c1f510`.
- [ ] Keep tests in root `css_test.go`; modify production only for reproduced failures.
- [ ] Track Go test/vet and CSS fuzz independently; CI delay does not block follow-on work.

## Implementation plan

1. Inspect language attribute matching against the element namespace model used by type selectors.
2. Add SVG/foreign namespace nodes with exact and case-variant no-namespace attributes.
3. Add XML namespaced attribute and ancestor-inheritance controls.
4. Fix only the reproduced HTML-vs-foreign attribute-name case rule.
5. Record commits and CI outcomes in this file, the total plan, and roadmap.

## Progress

- [x] Stage recorded before implementation.
- [x] Added `TestCSSLangAttributeNamesRespectElementNamespace` in root `css_test.go` (test commit `9efcc78f24824dd5f3383ff14920a4ac9b0f1b74`), covering HTML folding, SVG exact matching, case variants, XML namespace, inheritance, functional matching, specificity, cascade, and serialization.
- [x] Fixed `matchesCSSLanguage` so no-namespace `lang` / literal `xml:lang` names use HTML case folding only on HTML/no-namespace elements; foreign elements now require exact spelling (fix commit `c932f2dcce2df59a644ba5c22dc56d918d974685`).
- [ ] Go run `50473280903` / `50473296422` and CSS fuzz run `50473280923` are running/queued.
- [ ] Stage accepted.
