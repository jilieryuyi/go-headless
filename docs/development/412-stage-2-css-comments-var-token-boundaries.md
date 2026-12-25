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
- [x] Add `TestCSSVarCommentsDoNotBreakFunctionTokensOrDependencyScanning` and `TestCSSVarCommentsInsideQuotedStringsRemainLiteral` in root `css_test.go` (`d0da4f4`), including commas and closing delimiters inside comments (`03edd5f`).
- [x] Tests exposed a real gap: comments adjacent to `var()` were not skipped, comments between function name and `(` prevented recognition, and delimiter-like punctuation inside comments could corrupt function/fallback boundaries.
- [x] Add `skipCSSComment` and apply comment skipping in the resolver, dependency scanner, `containsCSSVarFunction`, function-token opener, function-end scanner, and fallback argument splitter (`f002be3`, `89f6ce9`).
- [ ] Go CI [50420992729](https://github.com/jilieryuyi/go-headless/actions/runs/50420992729) and CSS fuzz [50420992756](https://github.com/jilieryuyi/go-headless/actions/runs/50420992756) are queued for final implementation commit `89f6ce9`. Local Go tests/vet have not been run in this environment. CI does not block Stage 413.

## Status

IMPLEMENTED; VALIDATION PENDING.
