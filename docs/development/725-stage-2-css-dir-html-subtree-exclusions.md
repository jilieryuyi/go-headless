# Stage 725 — CSS :dir() HTML-only subtree exclusions and root handling

**Status: PLAN ARCHIVED — implementation in progress**

## Context

The WHATWG HTML contained-text auto-directionality algorithm excludes descendant HTML `bdi`, `script`, `style`, and `textarea` scopes. It does not apply those HTML-element exclusions to foreign-namespace lookalikes. It also distinguishes descendants from the root element: when computing an element's own auto directionality (`canExcludeRoot=false`), the root itself is not excluded by those descendant-scope rules.

The current visitor checks `script` and `style` by local name without consistently requiring the HTML namespace, which can incorrectly hide foreign-content text and root content.

Reference: [WHATWG HTML — contained text auto directionality](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute), especially the descendant exclusion steps.

## Scope and acceptance criteria

- [ ] Apply `bdi`, `script`, `style`, and nested `textarea` exclusions only to HTML-namespace descendant elements.
- [ ] Do not exclude foreign-namespace elements merely because their local name is `bdi`, `script`, `style`, or `textarea`.
- [ ] Preserve the root-vs-descendant distinction: root content is scanned when resolving that root's own `dir=auto`; nested HTML special elements remain excluded.
- [ ] Add colocated tests for foreign-content lookalikes and root-vs-descendant behavior.
- [ ] Keep all CSS tests in root `css_test.go`.
- [ ] Verify exact-head Go Test/Vet on Ubuntu, macOS, Windows and bounded CSS fuzz independently.

## Implementation plan

1. Refactor the first-strong visitor so the HTML namespace and `root` flag gate all special-element exclusions.
2. Add foreign SVG lookalike fixtures for `bdi`, `script`, `style`, and `textarea`.
3. Add root/descendant regression cases for HTML script/style if supported by the parsed tree.
4. Keep production changes limited to behavior reproduced by colocated tests.
5. Update master plan, roadmap, and this stage record with exact commits and CI outcomes.

## Progress

- [x] Audited current WHATWG descendant-scope exclusion algorithm.
- [x] Archived Stage 725 plan before implementation.
- [ ] Correct HTML-only and root-aware exclusion handling.
- [ ] Add colocated regression tests.
- [ ] Record exact-head CI and fuzz results.

CI failures or delays do not block unrelated development increments.
