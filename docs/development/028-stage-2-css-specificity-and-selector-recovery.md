# Stage 2 — Compound specificity and selector-list recovery

## Scope

Extend regression coverage for repeated class components, selector-list cascade ordering, empty selector-list members, and malformed combinator sequences.

## Findings and behavior

- Repeated class components contribute one class-level specificity unit each; matching remains conjunctive, so `.card.active.active` matches only elements containing both classes.
- A selector list uses the specificity of the highest-specificity matching member for the rule. A lower-specificity member later in the same list must not overwrite the stronger matching member.
- Empty comma-separated members are discarded independently so valid members can still match.
- A focused zero-specificity ordering fixture exposed a real bug: the specificity counter treated the leading `*` in `*.card` as a type selector. The counter now explicitly ignores the universal selector.
- Leading, trailing, or repeated combinators invalidate that selector branch.

## Changes

- Added `TestCSSCompoundSpecificityAndSelectorListCascade`.
- Added `TestCSSSelectorListEmptyMembersAndInvalidCombinatorsRecover`.
- Fixed `selectorSpecificity` so a leading universal selector contributes zero, while type selectors continue to contribute one.
- Extended the universal-compound regression test to prove `.card` and `*.card` have equal specificity and source order decides the winner.
- Added repeated-class and selector-list cascade tests, plus empty-list and malformed-combinator recovery tests.
- Kept all CSS tests in `css_test.go`.

## Changed files

- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/028-stage-2-css-specificity-and-selector-recovery.md`

## Verification

Initial test commit: `c441b3e`. Specificity implementation fix: `846dc47`; final regression test commit: `72b2600`. GitHub Actions run `50090931634` for final test commit `72b2600`: Ubuntu `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed; Windows was setting up Go and macOS was queued at the latest check. Exact-commit cross-platform verification is still pending. No local Go test execution is claimed.

## Compatibility boundary

This remains a deliberately bounded selector subset. Attribute selectors, pseudo selectors, namespaces, selector functions, and full Selectors conformance are not included.
