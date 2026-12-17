# Development Roadmap

This roadmap is the source of truth for staged implementation. A milestone is complete only when its acceptance criteria and tests pass; documentation must be updated before moving to the next milestone.

## Milestone 0 — Repository foundation

**Status: implemented in the initial development commit**

- [x] Define pure-Go and no-external-browser constraints.
- [x] Establish the public Browser / Page / Document API.
- [x] Implement HTTP(S) navigation with context cancellation.
- [x] Parse HTML with an HTML5 parser.
- [x] Expose title, serialized HTML, response metadata, and basic tag/ID/class queries.
- [x] Add deterministic httptest coverage.
- [x] Add CI matrix for Linux, macOS, and Windows with CGO disabled.

## Milestone 1 — DOM core

**Next**

- [ ] Introduce explicit Node types and stable parent/child/sibling traversal APIs.
- [ ] Implement DOM mutation: append, insert, remove, replace, clone.
- [ ] Implement attributes and classList operations.
- [ ] Implement textContent and innerHTML / outerHTML semantics.
- [ ] Implement document lookup methods and a CSS selector adapter.
- [ ] Add DOM conformance tests for tree mutation and serialization.
- [ ] Define DOM exception/error behavior without exposing parser internals.

**Acceptance:** DOM tree operations are deterministic, mutation-safe, and covered by unit tests. The public API no longer requires consumers to depend on `x/net/html` types.

## Milestone 2 — CSS foundation

- [ ] CSS tokenizer and parser for stylesheet rules, declarations, at-rules, and errors.
- [ ] Selector matching for type, universal, ID, class, attribute, combinator, and pseudo-class selectors.
- [ ] Cascade origins, specificity, source order, inheritance, and initial values.
- [ ] Computed style model and style invalidation.
- [ ] External and inline stylesheet loading.

**Acceptance:** computed styles for the supported property/selector subset match reference fixtures.

## Milestone 3 — JavaScript runtime and browser bindings

- [ ] Integrate a pure-Go JavaScript runtime behind an engine interface (evaluate Goja as the first adapter).
- [ ] Implement per-page realms and `window` / `document` bindings.
- [ ] Implement DOM bindings and Web IDL-like conversion rules.
- [ ] Implement Promise jobs, microtask checkpoints, timers, and task scheduling.
- [ ] Add Fetch and XMLHttpRequest integration.
- [ ] Add script loading, defer/async behavior, and module support planning.

**Acceptance:** scripts can query and mutate the DOM and observe deterministic task/microtask ordering for the supported subset.

## Milestone 4 — Layout

- [ ] Box model and containing blocks.
- [ ] Block and inline formatting contexts.
- [ ] Text measurement, line breaking, and font fallback.
- [ ] Positioning, overflow, transforms.
- [ ] Flexbox.
- [ ] Grid.
- [ ] Viewport and media-query evaluation.

**Acceptance:** geometry fixtures for the supported layout subset match reference browser measurements within documented tolerances.

## Milestone 5 — Paint and screenshots

- [ ] Display list representation.
- [ ] Backgrounds, borders, text, replaced elements, images, and SVG.
- [ ] Clipping, opacity, transforms, stacking contexts.
- [ ] Pure-Go raster backend.
- [ ] PNG screenshot API and deterministic rendering fixtures.

**Acceptance:** representative static pages render to stable screenshots in CGO-disabled builds.

## Milestone 6 — Browser platform

- [ ] Cookie jar and origin model.
- [ ] LocalStorage and SessionStorage.
- [ ] History and location APIs.
- [ ] Events, MutationObserver, ResizeObserver, IntersectionObserver.
- [ ] iframe and browsing-context model.
- [ ] CORS and resource policy.
- [ ] WebSocket and additional platform APIs based on demand.

**Acceptance:** origin isolation and storage behavior pass targeted conformance tests.

## Milestone 7 — Automation and compatibility

- [ ] Locator and wait APIs.
- [ ] Mouse, keyboard, form input, scrolling.
- [ ] Network interception and request diagnostics.
- [ ] PDF export.
- [ ] Web Platform Tests integration and compatibility dashboard.
- [ ] Benchmarks, fuzzing, memory limits, and security hardening.

**Acceptance:** documented compatibility profile, repeatable tests, and usable automation examples.

## Engineering policy

- Work directly on `main` as requested for this repository.
- Keep tests for the same module together.
- Do not claim full browser or standards compatibility based on a small subset.
- Prefer small, reviewable commits and update this roadmap when a milestone changes.
- CI failures are recorded and investigated, but do not silently redefine feature correctness.
