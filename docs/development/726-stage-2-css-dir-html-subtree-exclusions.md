# Stage 726 — CSS :dir() HTML-only subtree exclusions and root handling

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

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
- [x] Go Test/Vet passed on Ubuntu, macOS, and Windows (run [50489434750](https://github.com/jilieryuyi/go-headless/actions/runs/50489434750)).
- [ ] Bounded CSS fuzz run [50489434716](https://github.com/jilieryuyi/go-headless/actions/runs/50489434716) remains in progress.

## Implementation plan

1. Refactor the first-strong visitor so the HTML namespace and `root` flag gate all special-element exclusions.
2. Add foreign SVG lookalike fixtures for `bdi`, `script`, `style`, and `textarea`.
3. Add root/descendant regression cases for HTML script/style if supported by the parsed tree.
4. Keep production changes limited to behavior reproduced by colocated tests.
5. Update master plan, roadmap, and this stage record with exact commits and CI outcomes.

## Progress

- [x] Audited current WHATWG descendant-scope exclusion algorithm.
- [x] Archived Stage 726 plan before implementation.
- [x] Correct HTML-only and root-aware exclusion handling in `css.go` (commit `0d0c91219f180e7bf991838d44c96e89eac4b397`).
- [x] Add colocated regression tests in root `css_test.go` (commit `23d8891220e7ca9a09c43b975b8c0dfa514cdf31`).
- [x] Go Test/Vet run `50489434750` passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz run `50489434716` passed all five bounded fuzz steps.

CI failures or delays do not block unrelated development increments.


## Validation checkpoint
- [x] Go Test/Vet [50489434750](https://github.com/jilieryuyi/go-headless/actions/runs/50489434750) passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50489434716](https://github.com/jilieryuyi/go-headless/actions/runs/50489434716) passed all five bounded steps.
