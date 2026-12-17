# Stage 1 DOM descendant selectors

## Scope

Add the CSS descendant combinator to the existing bounded DOM selector subset. Whitespace separates compound selector components; quoted attribute values retain internal whitespace.

## Behavior

- Supports chains such as `div span`, `.outer .middle input`, and `main input[type=text]`.
- Each component is evaluated using the existing tag, ID, class, and attribute predicates.
- Matching walks ancestor chains and permits intermediate unmatched ancestors.
- Whitespace inside quoted attribute values is not treated as a combinator.
- Child (`>`), adjacent/general sibling (`+`, `~`), and selector-list (comma) syntax remain unsupported.

## Tests

Tests are colocated in `document_test.go` and cover multi-level ancestry, first-match ordering, quoted attribute whitespace, and rejected combinators/lists.

## Verification

GitHub Actions for the preceding selector-fuzz commit was queued at the time of this change. The current commit requires its own CI run; no passing result is assumed.
