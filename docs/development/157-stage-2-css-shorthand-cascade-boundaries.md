# Stage 157 — CSS shorthand expansion and cascade boundaries

## Goal

Audit the interaction between supported shorthand expansion and the cascade. Confirm that expanded longhands preserve declaration source order, importance, selector specificity, and style-element order.

## Planned work

- [ ] Add computed-style regression coverage for shorthand followed by longhand and the reverse order.
- [ ] Cover important shorthand versus normal longhand, and normal shorthand versus important longhand.
- [ ] Cover selector specificity and source order when declarations expand to the same longhand.
- [ ] Cover supported overflow axis expansion.
- [ ] Fix only reproducible implementation defects; keep tests in root `css_test.go`.
- [ ] Run focused tests, full tests/vet, and the CSS Fuzz workflow.
- [ ] Record validation and update the plan and roadmap.

## Progress

Plan created before implementation after auditing `parseCSSDeclarationsWithoutCommentRemoval`, `expandCSSDeclaration`, `setCSSDeclaration`, and `computeNodeStyleCached`.

## Validation

Pending.
