# Stage 243 — CSS select placeholder option text-value whitespace

## Goal

Treat an option without an explicit `value` attribute as having an empty value when its text content consists only of HTML ASCII whitespace, matching the option value fallback semantics used by required-select placeholder detection.

## Plan and progress

- [ ] Audit the fallback value derivation for options without an explicit `value` attribute.
- [ ] Treat ASCII-whitespace-only option text as an empty value while preserving non-whitespace text.
- [ ] Add colocated root `css_test.go` regressions for whitespace-only and non-empty fallback text.
- [ ] Run focused/full tests, vet, cross-platform CI, and bounded CSS fuzzing; record results without blocking later stages.

## Scope

- Static required-select placeholder option detection only.
- Keep tests beside the CSS implementation in root `css_test.go`.
- Do not change explicit `value` attribute semantics.

## Progress log

- Planned after Stage 242 review: the fallback currently concatenates raw descendant text and compares it directly with an empty string, so whitespace-only text is incorrectly considered a non-empty value.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
