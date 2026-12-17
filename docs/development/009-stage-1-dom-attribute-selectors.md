# Stage 1 DOM selectors: attribute selectors

## Scope

Extend the intentionally small selector subset with attribute presence selectors (`[attr]`) and exact-value selectors (`[attr=value]`). Values may be unquoted tokens or single-/double-quoted strings. Attribute names are matched case-insensitively, while values are exact and case-sensitive.

## Implementation

- Added attribute selector parsing to the existing selector predicate path.
- Kept traversal order and `QuerySelector` first-match behavior unchanged.
- Invalid and unsupported forms return no matches, consistent with the existing API's non-error selector contract.
- Compound selectors, selector lists, operators such as `~=`/ `|=`/ `^=`/ `$`/ `*=`, escapes, and combinators remain unsupported.
- Tests remain colocated in `document_test.go` beside `document.go`.

## Tests

Covered attribute presence, unquoted and quoted exact values, empty values, missing attributes, first-match behavior, and malformed/unsupported expressions.

## Verification

- Added focused unit tests.
- Cross-platform GitHub Actions verification is pending; no passing result is claimed here.
