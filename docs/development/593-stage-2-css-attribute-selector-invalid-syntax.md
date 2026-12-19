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
- [x] Plan archived in `docs/development/000-development-plan.md` before implementation.
- [ ] Add colocated malformed/valid syntax matrix tests.
- [ ] Verify fail-closed behavior and selector-list branch handling.
- [ ] Correct parser behavior only when a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 594.

## Acceptance
- Invalid attribute selector syntax never matches.
- Valid escape and flag syntax remains accepted.
- Invalid branches do not accidentally invalidate forgiving selector lists or permit invalid selectors in unforgiving contexts.
- Parser changes preserve existing valid selector behavior.

## Status
PLANNED.
