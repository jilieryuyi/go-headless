# Stage 725 — CSS :dir() argument normalization

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

The :dir() pseudo-class now matches resolved LTR/RTL directionality and has coverage for inheritance, form controls, nested scopes, and first-strong traversal. The parser also normalizes its identifier argument. This stage locks down CSS syntax boundaries so case folding, escaped identifiers, comments, and whitespace do not change valid matching, while malformed arguments are rejected predictably.

## Scope and acceptance criteria

- [ ] Accept `ltr`/`rtl` identifiers case-insensitively.
- [ ] Decode escaped CSS identifiers and canonicalize serialization to lowercase direction tokens.
- [ ] Ignore CSS comments and surrounding whitespace where CSS syntax permits them.
- [ ] Reject empty, quoted, unknown, and multi-token arguments.
- [ ] Verify invalid alternatives are discarded only in forgiving `:is()` selector lists; valid alternatives remain usable.
- [ ] Verify specificity and cascade through `:is()`, `:not()`, and `:has()`.
- [ ] Keep CSS tests in root `css_test.go`; production changes require a reproduced defect.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently; CI failures do not block development.

## Implementation plan

1. Audit :dir() argument normalization and CSS comment handling.
2. Add direct and functional selector tests for case, escapes, comments, whitespace, and invalid syntax.
3. Assert canonical serialization, specificity, and cascade.
4. Make minimal parser/matcher corrections only for reproduced defects.
5. Update master plan, roadmap, and this stage record with commits and validation outcomes.

## Progress

- [x] Audited current :dir() normalization and comment-removal behavior.
- [x] Archived Stage 725 plan before implementation.
- [x] Added `TestCSSDirArgumentNormalizationCoversEscapesCommentsAndForgivingLists` to root `css_test.go` (commit `ee78ba8e118d1dac98c68bc4e8c9a4c713e9e770`).
- [x] Current parser correctly canonicalizes case/escapes/comments and rejects invalid forms; forgiving `:is()` preserves the valid alternative, so no production change was required.
- [x] Go Test/Vet run `50489470918` passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz run `50489470936` remains in progress.


## Validation
- [ ] Exact-head Go Test/Vet on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz.
- No production changes have been made; implementation changes will be considered only if the new regressions reproduce a defect.
