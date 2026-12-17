# Stage 2 — CSS child combinator

## Scope

Add the CSS child combinator (`>`) to the existing subset of compound selectors and descendant selectors.

## Implementation

- Parse whitespace-separated descendant relationships and explicit child relationships into separate combinator entries.
- Match child relationships against the immediate element parent only.
- Preserve descendant matching by walking ancestors for whitespace combinators.
- Reject malformed leading, trailing, or repeated child combinators.
- Continue to reject unsupported sibling combinators, attribute selectors, and pseudo selectors.

## Tests and organization

- Added direct-child, non-direct-descendant, mixed-chain, and malformed-selector cases to `css_test.go`.
- Existing selector-list and descendant behavior remains covered in the same test file.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/022-stage-2-css-child-combinator.md`

## Verification

The exact code/test commit is checked with GitHub Actions after push. No local test execution is claimed.

## Limitations

Adjacent/general sibling combinators, attribute selectors, pseudo selectors, escaped selector identifiers, and complete Selectors compatibility remain unsupported.
