# Stage 1811 — Validate media operators before comment removal

## Problem

The user reported four full-suite failures in `TestCSSViewportMediaCommentsAroundModifiersAndOperators`. Three visible examples accepted malformed queries because `stylesheetMediaAppliesForViewport` removed comments before validating operator boundaries:

- `screen/**/and(min-width: 600px)`
- `screen and(min-width: 600px)`
- `screen and/* comment */(min-width: 600px)`

Removing comments first erased the lexical evidence needed to reject the malformed conjunction. The same issue applies to nested `or` expressions.

## Fix

- Validate `and` / `or` boundaries against the original query before comment removal.
- Recursively validate parenthesized groups, so nested media conditions receive the same check.
- Keep normal comment removal for downstream feature parsing after lexical validation succeeds.
- Add a regression for a comment attempting to replace whitespace after nested `or`.
- Keep tests grouped in the existing `page_pipeline_test.go`; do not add a test file.

## Progress

- [x] Trace the comment-removal-before-validation regression.
- [x] Add original-source operator-boundary validation, including nested groups.
- [x] Replace the ineffective splitter-based guard with a dedicated lexical boundary pass after the failure reproduced.
- [x] Apply the lexical boundary pass at the shared splitter boundary, including nested operator cases.
- [x] Add regression coverage for a comment adjacent to nested `or`.
- [ ] Verify focused and full local tests after the fix.
- [x] Commit directly to `main`; CI ignored.

## Verification

The user-reported full-suite run failed before this correction. The dedicated lexical-pass correction has been committed, but no passing test result is claimed until the user runs the commands below.

```powershell
go test . -run '^TestCSSViewportMediaCommentsAroundModifiersAndOperators$' -count=20 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```


## Follow-up compiler correction

- [x] Replaced the media scanner's apostrophe rune literal with the equivalent byte comparison (`ch == 39`) to avoid recurring source-escaping corruption in the quote-handling branch.
- [ ] Re-run the focused lexical tests and the full test suite; no passing result is claimed yet.
