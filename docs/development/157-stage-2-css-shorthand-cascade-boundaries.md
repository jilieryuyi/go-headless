# Stage 157 — CSS shorthand expansion and cascade boundaries

## Goal

Audit the interaction between supported shorthand expansion and the cascade. Confirm that expanded longhands preserve declaration source order, importance, selector specificity, and style-element order.

## Planned work

- [x] Add computed-style regression coverage for shorthand followed by longhand and the reverse order.
- [x] Cover important shorthand versus normal longhand, and normal shorthand versus important longhand.
- [x] Cover selector specificity and source order when declarations expand to the same longhand.
- [x] Cover supported overflow axis expansion.
- [ ] Fix only reproducible implementation defects; keep tests in root `css_test.go`.
- [ ] Run focused tests, full tests/vet, and the CSS Fuzz workflow.
- [ ] Record validation and update the plan and roadmap.

## Progress

Plan created before implementation after auditing `parseCSSDeclarationsWithoutCommentRemoval`, `expandCSSDeclaration`, `setCSSDeclaration`, and `computeNodeStyleCached`. Added a single grouped computed-style regression test in root `css_test.go`. The first CI run correctly rejected the fixture's expected specificity: an ID shorthand must outrank a class longhand. The fixture was corrected to compare an ID selector against an ID-plus-class selector; no production code change was warranted.

## Validation

- [ ] Go tests/vet and CSS Fuzz workflows pending for the new regression test.
