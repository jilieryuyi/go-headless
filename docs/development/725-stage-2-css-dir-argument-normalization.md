# Stage 725 — CSS :dir() argument normalization

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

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
- [x] Added `TestCSSDirArgumentNormalizationCoversEscapesCommentsAndForgivingLists` to root `css_test.go` (commits `ee78ba8e118d1dac98c68bc4e8c9a4c713e9e770`, `55d3f574c696225f6ba4ce2794ddcd0e2af87024`, and `8e5797fb2f3468a2ab58713952b4e190ac40e31a`).
- [x] Added `TestCSSDirPseudoClassArgumentNormalization` covering `:not()`/`:has()` invalid arguments and cascade (commits `55d3f574c696225f6ba4ce2794ddcd0e2af87024`, `8e5797fb2f3468a2ab58713952b4e190ac40e31a`).
- [x] Current parser correctly canonicalizes case/escapes/comments and rejects invalid forms; forgiving `:is()` preserves the valid alternative, so no production change was required.
- [x] Go Test/Vet run `50489470918` passed on Ubuntu, macOS, and Windows for the initial normalization tests.
- [x] Exact-head Go Test/Vet run [50489704472](https://github.com/jilieryuyi/go-headless/actions/runs/50489704472) passed on Ubuntu, macOS, and Windows including the additional `:not()`/`:has()` and cascade assertions.
- [x] CSS fuzz run `50489470936` passed all five bounded fuzz steps.


## Validation
- [x] Exact-head Go Test/Vet [50489704472](https://github.com/jilieryuyi/go-headless/actions/runs/50489704472) passed on all three platforms.
- [x] Bounded CSS fuzz [50489704550](https://github.com/jilieryuyi/go-headless/actions/runs/50489704550) passed all five steps.
- No production changes have been made; implementation changes will be considered only if the new regressions reproduce a defect.
