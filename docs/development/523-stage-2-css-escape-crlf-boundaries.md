# Stage 523 — CSS escape length and CRLF terminator handling

## Goal
Verify the CSS escape scanner honors the six-hex-digit limit and consumes CRLF as one optional hexadecimal-escape terminator without turning either byte into selector whitespace.

## Scope
- Cover exactly six hexadecimal digits followed by an identifier character.
- Cover CRLF as the optional whitespace terminator after a hexadecimal escape.
- Verify a real following combinator remains structural and the escaped token remains intact.
- Keep CSS tests in root `css_test.go`.
- Change production code only if these boundary cases expose a defect.

## Progress
- [x] Inspected `consumeCSSEscape`; it caps hexadecimal escapes at six digits and has explicit CRLF handling.
- [x] Added a six-digit escape test proving a seventh hexadecimal character remains outside the escape.
- [x] Added CRLF optional-terminator coverage and verified a following real combinator remains structural.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [x] CI exposed an invalid Go escape in an existing fuzz seed and a malformed redundant selector-fixture statement; both were corrected on `main` (commits `e075daf` and `4c15ff5`).
- [ ] Re-run focused/full Go tests and vet on the corrected HEAD; validation remains pending.
- [ ] Inspect exact-commit CI without blocking further stages.

## Status
IMPLEMENTED; VALIDATION PENDING.
