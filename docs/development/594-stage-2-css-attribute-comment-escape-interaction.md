# Stage 594 — Attribute comment/escape interaction

## Goal
Verify CSS comment removal around attribute selector tokens does not corrupt quoted strings or escaped identifiers, and malformed operator/flag sequences remain invalid.

## Scope
- Comments adjacent to attribute names, operators, values, and flags.
- Comment-like text inside quoted attribute values.
- Comments between the characters of multi-character operators.
- Unterminated comments/strings and malformed operator suffixes.
- Escaped delimiters and namespace separators.
- Keep tests in root `css_test.go`; production changes require a demonstrated conformance regression.

## Progress
- [x] Reviewed existing comment-boundary coverage in `TestCSSAttributeSelectorCommentBoundariesPreserveFlagsAndValues`, `TestCSSAttributeSelectorCommentFlagsReachStylesheetCascade`, and namespace comment-boundary tests.
- [x] Added `TestCSSAttributeCommentOperatorAndQuotedValueBoundaries` and `TestCSSAttributeCommentEscapeInteraction` in root `css_test.go`.
- [x] Covered malformed operator spacing, missing values, invalid suffixes, unterminated quoted values, valid comments between operator characters, and literal comment-like quoted text.
- [x] Existing colocated tests cover escaped comment delimiters, unterminated comments, and namespace-prefix comments; the new interaction test covers comments adjacent to escaped literal-colon names and attribute value flags.
- [x] No parser production defect demonstrated; no production change required.
- [x] Test commit: `7fd6cbe70e36aac6fa3e797d83cadd4cf32cfa3b`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet when available. CI failures/queue delays do not block Stage 595.

## Acceptance
- Comments are removed only where CSS tokenization requires.
- Quoted comment-like text remains literal.
- Valid escaped identifiers and namespace separators remain intact.
- Malformed attribute selectors fail closed and do not suppress valid sibling selectors.

## Status
REGRESSION TEST COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI/LOCAL TEST VALIDATION PENDING.


## Additional CI snapshot
- Go [50452051161](https://github.com/jilieryuyi/go-headless/actions/runs/50452051161): queued.
- CSS relative-selector Fuzz [50452051186](https://github.com/jilieryuyi/go-headless/actions/runs/50452051186): in progress at refresh.
- Latest Stage 595 test commits have their own CI runs; CI delays do not block Stage 596.
