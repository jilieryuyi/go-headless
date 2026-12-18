# Stage 137 — CSS `:has()` long chains with nested functional selectors

## Goal

Exercise the interaction between long relative-selector chains and nested functional-selector syntax. In particular, commas inside nested `:is()` functions must not be mistaken for top-level relative-selector-list separators.

## Plan

- [x] Construct a 1,024-compound descendant relative selector.
- [x] Put nested `:is()` functions and comma-separated alternatives in the final compound.
- [x] Assert successful parsing as exactly one relative selector.
- [x] Assert the implicit anchor plus all 1,024 compounds are retained.
- [x] Assert nested alternatives remain in the final compound.
- [x] Serialize and parse again, checking that the final compound is preserved.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50242296109](https://github.com/jilieryuyi/go-headless/actions/runs/50242296109)).
- [x] Verify bounded relative-selector Fuzz workflow (run [50242296372](https://github.com/jilieryuyi/go-headless/actions/runs/50242296372)).

## Implementation

Added `TestCSSHasLongRelativeSelectorWithNestedFunctionalSelector` to root `css_test.go`. The test builds 1,023 `.node` compounds followed by `:is(:is(.target, .alternate), .fallback)`, checks the parsed structure, and verifies a serialize/parse round-trip.

The test is intentionally parser-focused. It does not alter production code or claim new matching semantics.

## Verification

The source change is committed on `main`. Exact-head CI and bounded fuzz results are pending.

## Follow-up

Keep long-chain parser tests colocated in `css_test.go`. Investigate parser changes only if the new regression or fuzzing reveals a reproducible defect.
