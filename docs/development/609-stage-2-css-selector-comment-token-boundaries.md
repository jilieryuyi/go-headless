# Stage 609 — CSS comments at selector token boundaries

**Status: PLANNED**

## Objective
Resolve the remaining CI failures involving comments between namespace-qualified names and selector tokens, while preserving comment-like text inside quoted attribute values and functional pseudo arguments.

## Evidence
The Stage 604 Go matrix logs include failures for:
- A namespace separator split by a comment, e.g. `[xlink/**/|href=...]`.
- Comment-looking text inside quoted attribute values, e.g. `"literal /* .x */ A\\2b B"`.
- Functional selector lists nested inside `:has()` with comments at attribute-token boundaries.

These failures predate Stages 605–608 and require exact-head reproduction before attributing them to current code.

## Plan
- [ ] Add isolated colocated tests for comments before/after namespace separators, around attribute operators, and inside quoted strings.
- [ ] Compare behavior across top-level selectors and nested `:is()`, `:where()`, `:not()`, and `:has()`.
- [ ] Identify whether comments are removed too early, too late, or in a context that changes token boundaries.
- [ ] Fix only the demonstrated tokenization/normalization defect; preserve quoted string contents and CSS escape boundaries.
- [ ] Assert selector matching, parse/serialize/parse stability, specificity, and computed-style cascade.
- [ ] Run focused/full tests and vet; inspect exact-head Go/CSS Fuzz CI. CI failure or queue delay does not block Stage 610.

## Constraints
- Continue directly on `main`.
- Keep all CSS tests together in root `css_test.go`.
- Update archived plans and roadmap as progress changes.
