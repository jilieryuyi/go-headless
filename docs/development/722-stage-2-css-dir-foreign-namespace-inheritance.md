# Stage 722 — CSS :dir() foreign-namespace direction inheritance

**Status: PLAN ARCHIVED — implementation in progress**

## Context

A standards audit of the Stage 718/719 foreign-content behavior against the current WHATWG HTML Living Standard found that the HTML `dir` attribute is defined only for HTML elements. Elements from other namespaces do not have an HTML `dir` attribute even if their DOM attribute list contains a literal `dir`/ `Dir` name; their directionality inherits from the parent.

The same rule applies when scanning descendant text for an HTML `dir=auto` element: a foreign-namespace `dir` attribute must not create an HTML directionality boundary or hide that descendant's text.

Reference: [WHATWG HTML — The dir attribute, foreign namespace rule and directionality algorithms](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute).

## Scope and acceptance criteria

- [x] Only recognize `dir` attributes on HTML-namespace elements in `cssResolvedDirection`.
- [x] Only treat valid HTML-namespace `dir` states as nested directionality boundaries during `dir=auto` first-strong scans.
- [x] Ignore literal `dir` and differently cased `Dir` attributes on SVG/MathML/other foreign elements for `:dir()`.
- [x] Ensure foreign-content text still contributes to an ancestor HTML `dir=auto` scan.
- [x] Correct Stage 719 tests that previously encoded foreign attributes as directionality boundaries.
- [ ] Keep all CSS regression tests colocated in root `css_test.go`.
- [x] Verify exact-head Go Test/Vet on Ubuntu, macOS, and Windows (run [50488734403](https://github.com/jilieryuyi/go-headless/actions/runs/50488734403)).
- [ ] Bounded CSS fuzz run [50488734427](https://github.com/jilieryuyi/go-headless/actions/runs/50488734427) remains in progress.

## Implementation plan

1. Remove foreign-namespace `dir` handling from `cssResolvedDirection`.
2. Remove foreign-namespace `dir` handling from nested-scope exclusion in `cssFirstStrongDirection`.
3. Update colocated tests to prove foreign attributes are ignored and foreign text remains visible to ancestor `dir=auto`.
4. Preserve HTML `dir` case-insensitivity and foreign attribute case sensitivity as DOM facts, without assigning foreign directionality semantics.
5. Update master plan, roadmap, and Stage 718/719 records with the standards correction.

## Progress

- [x] Audited the foreign-content rule in the current WHATWG HTML Living Standard.
- [x] Archived this plan before implementation.
- [x] Correct production direction resolution and first-strong scope handling in `css.go` (commit `2edf97d380e701d76a8c0eb706afd3e2ac10dd78`).
- [x] Correct colocated regression tests in `css_test.go` (commit `2019956085364dfb84b954757b2091ca5ae1abcd`).
- [ ] Record exact-head CI and fuzz results.

CI failures or delays do not block unrelated development increments.


## Validation
- [x] Exact-head Go Test/Vet passed on Ubuntu, macOS, and Windows in run [50488734403](https://github.com/jilieryuyi/go-headless/actions/runs/50488734403).
- [ ] Bounded CSS fuzz run [50488734427](https://github.com/jilieryuyi/go-headless/actions/runs/50488734427) remains in progress.
