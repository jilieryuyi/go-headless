# Stage 536 — CSS comments at functional pseudo-class name boundaries

## Goal
Verify CSS comment removal at functional pseudo-class name and opening-parenthesis boundaries preserves tokenization and matching semantics.

## Scope
- Cover comments between the pseudo-class colon and function name.
- Cover comments between the function name and opening parenthesis.
- Cover comments within a pseudo-class identifier where removal joins the name token.
- Exercise case-insensitive functional pseudo names with comment boundaries.
- Validate :lang(), :nth-child(), :is(), and :has() through parsing and stylesheet matching.
- Keep tests in root css_test.go; change production code only for demonstrated defects.

## Progress
- [x] Inspected pseudo-class name normalization and existing ASCII case-insensitivity/comment-adjacency tests.
- [x] Added parser/runtime cases for comments between `:` and the pseudo name, between the pseudo name and `(`, and inside the pseudo name.
- [x] Covered case-insensitive `:IS()` and `:HAS()` functional names.
- [x] Added stylesheet cascade coverage for `:lang()`, `:nth-child()`, `:is()`, and `:has()` comment boundaries.
- [x] No production-code defect demonstrated by the current source-level inspection; production code remains unchanged pending CI.
- [x] Exact-commit Go run [4598](https://github.com/jilieryuyi/go-headless/actions/runs/50443780500): Ubuntu and Windows test/vet steps passed; macOS remained queued at last check.
- [x] Exact-commit CSS Fuzz run [761](https://github.com/jilieryuyi/go-headless/actions/runs/50443780459) was in progress at last check.
- [ ] Complete macOS and CSS Fuzz validation; failures/queue delays do not block Stage 537.

## Status
IMPLEMENTED; VALIDATION PENDING.
