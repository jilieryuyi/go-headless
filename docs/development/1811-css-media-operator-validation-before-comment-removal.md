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


## Follow-up lexical-boundary regressions

The next user run exposed three false rejections:

- A hex-escape terminator whitespace and an escaped newline were incorrectly treated as boundaries before a following `and`.
- A comment embedded inside the feature identifier `color` made the trailing `or` look like a standalone operator.

The scanner now tracks the previous **non-comment** source byte and treats an escaped sequence as part of the identifier token. It therefore ignores `and` / `or` when they continue an escaped or comment-separated identifier, while retaining strict checks for actual media operators. The quote-state branch was also normalized so escaped quote handling remains syntactically valid.

- [x] Fix escaped-identifier continuation detection.
- [x] Fix comments embedded within feature identifiers.
- [x] Restore correct quoted-string newline validation.
- [ ] Re-run focused lexical regressions and the full suite; awaiting user verification.


## Follow-up structural repair

A subsequent user test run reported parser errors at every function declaration following the lexical scanner. Inspection found that the scanner's quote-state branch had become structurally malformed (a missing closing brace and a stray conditional), so the compiler interpreted subsequent top-level functions as nested declarations.

- [x] Replaced the entire `cssMediaOperatorBoundariesValid` function with a clean, balanced implementation.
- [x] Restored quoted-string handling, CSS escape consumption, comment skipping, and logical-operator boundary checks in one coherent scan loop.
- [x] Re-fetched `main` and verified the function closes before `stylesheetMediaAppliesForViewport`.
- [ ] Await focused and full local test results; source inspection is not a substitute for compilation.


## Follow-up: comment cannot join a media type to an operator

A regression showed that `screen/**/and(...)` could pass after comment removal because the scanner correctly treated `and` as part of the joined identifier, but the downstream media-query path still accepted the malformed form.

The original-source scanner now has a narrow check at a comment boundary: when the token immediately before the comment decodes to a recognized media type, a following standalone `and` or `or` token is rejected if the comment was the only separator. This deliberately does not reject comments inside ordinary feature identifiers such as `col/*...*/or`, which must join to `color`.

- [x] Reject comment-joined media-type/operator boundaries.
- [x] Preserve comment joining inside ordinary feature identifiers.
- [ ] Await focused and full test results.


### Follow-up correction

The first boundary guard relied on the generic CSS identifier decoder for the token before the comment. The reported case demonstrated that this path did not reliably classify the plain source spelling `screen` in this scanner context. The guard now checks the lowercase plain token directly first, then falls back to decoded CSS-identifier handling for escaped media-type spellings. This keeps the check local to the comment boundary and avoids changing feature-name token joining.
