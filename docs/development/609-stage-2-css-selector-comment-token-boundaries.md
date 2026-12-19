# Stage 609 — CSS comments at selector token boundaries

**Status: TEST COVERAGE ADDED; VALIDATION PENDING**

## Objective
Resolve the remaining CI failures involving comments between namespace-qualified names and selector tokens, while preserving comment-like text inside quoted attribute values and functional pseudo arguments.

## Evidence
The Stage 604 Go matrix logs include failures for:
- A namespace separator split by a comment, e.g. `[xlink/**/|href=...]`.
- Comment-looking text inside quoted attribute values, e.g. `"literal /* .x */ A\\2b B"`.
- Functional selector lists nested inside `:has()` with comments at attribute-token boundaries.

These failures predate Stages 605–608 and require exact-head reproduction before attributing them to current code. Test-only commit `7a13c74834d8d4824e24b14282e81a747bdd1ba4` adds focused comment-boundary coverage; no production change has been made for this stage.

## Plan
- [x] Added `TestCSSAttributeSelectorCommentTokenBoundaries` in root `css_test.go`, covering comments before/after namespace separators, before operators, inside quoted values, and nested `:is()`.
- [ ] Compare behavior across top-level selectors and nested `:is()`, `:where()`, `:not()`, and `:has()`; initial focused cases have not yet been validated by CI.
- [ ] Identify whether comments are removed too early, too late, or in a context that changes token boundaries; do not change production code without a reproduced failure.
- [ ] Fix only a demonstrated tokenization/normalization defect; preserve quoted string contents and CSS escape boundaries.
- [ ] Assert selector matching, parse/serialize/parse stability, specificity, and computed-style cascade.
- [ ] Go run [50454757628](https://github.com/jilieryuyi/go-headless/actions/runs/50454757628) and CSS Fuzz run [50454757631](https://github.com/jilieryuyi/go-headless/actions/runs/50454757631) for comment tests are queued. Latest fixture repair run: Go [50454822879](https://github.com/jilieryuyi/go-headless/actions/runs/50454822879), CSS Fuzz [50454822878](https://github.com/jilieryuyi/go-headless/actions/runs/50454822878), both queued.

## Constraints
- Continue directly on `main`.
- Keep all CSS tests together in root `css_test.go`.
- Update archived plans and roadmap as progress changes.
