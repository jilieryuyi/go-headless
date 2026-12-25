# Stage 593 — Attribute selector invalid syntax

## Goal
Audit malformed CSS attribute selector syntax and ensure invalid selectors fail closed without corrupting neighboring valid selectors.

## Scope
- Duplicate/unknown flags and malformed flag suffixes.
- Missing values and invalid operators.
- Unterminated strings and invalid escapes.
- Valid quoted/unquoted values, escaped identifiers, and case-insensitive flag spellings.
- Forgiving versus unforgiving selector-list behavior.
- Keep tests in root `css_test.go`; production changes require a demonstrated conformance regression.

## Progress
- [x] Reviewed existing malformed-input coverage in `TestCSSAttributeSelectorCaseFlagsAndMalformedInputs`.
- [x] Reviewed recovery coverage in `TestCSSInvalidAttributeSelectorRecovery` and `TestCSSHasInvalidAttributeBranchRecovery`.
- [x] Added `TestCSSWhereInvalidAttributeBranchRecovery` to verify a valid `:where()` branch survives a malformed attribute branch while an invalid-only branch is discarded.
- [x] Existing tests cover missing values, invalid operators, duplicate/unknown flags, unterminated strings, malformed brackets, escaped delimiters, and forgiving/unforgiving pseudo-class recovery.
- [x] No production parser defect demonstrated; no parser production changes required.
- [x] New test commit: `bd8229e40a0eb7251ef820567bb7636269b4d72b`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet when an execution environment is available. CI failures/queue delays do not block Stage 594.

## Acceptance
- Invalid attribute selector syntax never matches.
- Valid escape and flag syntax remains accepted.
- Invalid branches do not accidentally invalidate forgiving selector lists or permit invalid selectors in unforgiving contexts.
- Parser changes preserve existing valid selector behavior.

## Status
REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI/LOCAL TEST VALIDATION PENDING.


## CI snapshot
- Go [50451872714](https://github.com/jilieryuyi/go-headless/actions/runs/50451872714): queued.
- CSS relative-selector Fuzz [50451872668](https://github.com/jilieryuyi/go-headless/actions/runs/50451872668): queued.
- Exact-head validation remains pending; CI delay does not block Stage 594.
