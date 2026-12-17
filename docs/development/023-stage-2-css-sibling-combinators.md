# Stage 2 — CSS sibling combinators

## Scope

Implement adjacent-sibling (`+`) and general-sibling (`~`) relationships for the supported selector subset.

## Implementation

- Parse `+` and `~` as explicit combinators alongside descendant whitespace and child `>`.
- Match adjacent siblings against the nearest preceding element sibling.
- Match general siblings against any preceding element sibling.
- Ignore text and comment nodes when traversing siblings.
- Reject leading, trailing, or repeated combinators and preserve existing compound, descendant, and child selector behavior.

## Tests and organization

- Added sibling, mixed-chain, malformed-selector, and text-node-skipping regression cases to `css_test.go`.
- All CSS tests remain consolidated in that module test file.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/023-stage-2-css-sibling-combinators.md`

## Verification

The code/test commit is checked through GitHub Actions after push. No local test execution is claimed.

## Limitations

Attribute selectors, pseudo selectors, escaped selector identifiers, namespaces, and complete Selectors compatibility remain unsupported.
