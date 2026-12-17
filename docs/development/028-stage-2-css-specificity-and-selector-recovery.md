# Stage 2 — Compound specificity and selector-list recovery

## Scope

Extend regression coverage for repeated class components, selector-list cascade ordering, empty selector-list members, and malformed combinator sequences.

## Findings and behavior

- Repeated class components contribute one class-level specificity unit each; matching remains conjunctive, so `.card.active.active` matches only elements containing both classes.
- A selector list uses the specificity of the highest-specificity matching member for the rule. A lower-specificity member later in the same list must not overwrite the stronger matching member.
- Empty comma-separated members are discarded independently so valid members can still match.
- Leading, trailing, or repeated combinators invalidate that selector branch.

## Changes

- Added `TestCSSCompoundSpecificityAndSelectorListCascade`.
- Added `TestCSSSelectorListEmptyMembersAndInvalidCombinatorsRecover`.
- Kept all CSS tests in `css_test.go`; no implementation change was needed because the existing parser and cascade comparison satisfy these cases.

## Changed files

- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/028-stage-2-css-specificity-and-selector-recovery.md`

## Verification

Test commit: `c441b3e`. Its GitHub Actions run was not yet visible at the time this record was written. The prior universal-compound run `50090494792` had Ubuntu and Windows tests plus vet passing, while macOS remained queued. No local Go test execution is claimed.

## Compatibility boundary

This remains a deliberately bounded selector subset. Attribute selectors, pseudo selectors, namespaces, selector functions, and full Selectors conformance are not included.
