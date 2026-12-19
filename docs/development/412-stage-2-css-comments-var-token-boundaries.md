# Stage 412 — CSS comments and var() token-stream boundaries

## Goal

Verify that CSS comments surrounding and separating `var()` tokens do not create false function matches, hide real references, or change fallback argument boundaries during custom-property substitution and dependency scanning.

## Planned changes

- Test comments before/after a real `var()` function and between a function identifier and its opening parenthesis.
- Test comment-like text inside quoted strings remains literal and does not create dependencies.
- Test comments inside fallback argument lists do not expose nested commas or hide nested real `var()` references.
- Add a document-level regression for a comment adjacent to a custom-property reference.
- Keep all CSS tests in root `css_test.go`; modify `css.go` only if tests demonstrate a defect.

## Progress

- [x] Audited the resolver, function-boundary scanner, fallback splitter, and existing escaped-identifier tests; escaped function names and nested functions already have direct coverage, but CSS comment token boundaries do not have a focused resolver/dependency integration test.
- [x] Add `TestCSSVarCommentsDoNotBreakFunctionTokensOrDependencyScanning` and `TestCSSVarCommentsInsideQuotedStringsRemainLiteral` in root `css_test.go` (`d0da4f4`).
- [x] The new tests exposed a real gap: comments adjacent to `var()` were not skipped and comments between the function name and `(` prevented recognition.
- [x] Add `skipCSSComment` and apply comment skipping consistently in the resolver, dependency scanner, `containsCSSVarFunction`, and function-token opener (`f002be3`).
- [ ] Go CI [50420921742](https://github.com/jilieryuyi/go-headless/actions/runs/50420921742) and CSS fuzz [50420921743](https://github.com/jilieryuyi/go-headless/actions/runs/50420921743) are queued for final implementation commit `f002be3`. Local Go tests/vet have not been run in this environment. CI does not block Stage 413.

## Status

IMPLEMENTED; VALIDATION PENDING.
