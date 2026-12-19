# Stage 725 — CSS :dir() argument normalization

**Status: IN PROGRESS — plan archived before implementation**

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
- [ ] Add argument-normalization regression coverage to root `css_test.go`.
- [ ] Correct parser behavior only if a regression test demonstrates a defect.
- [ ] Record exact-head Go Test/Vet and CSS fuzz outcomes.
