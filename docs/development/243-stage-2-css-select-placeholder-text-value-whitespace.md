# Stage 243 — CSS select placeholder option text-value whitespace

## Goal

Treat an option without an explicit `value` attribute as having an empty value when its text content consists only of HTML ASCII whitespace, matching the option value fallback semantics used by required-select placeholder detection.

## Plan and progress

- [x] Audit the fallback value derivation for options without an explicit `value` attribute.
- [x] Treat ASCII-whitespace-only option text as an empty value while preserving non-whitespace text.
- [x] Add colocated root `css_test.go` regressions for whitespace-only and non-empty fallback text.
- [x] Ubuntu and Windows full tests/vet passed in run `50293783576`.
- [x] Bounded CSS fuzz completed successfully in run `50293783575`.
- [ ] macOS remains queued; no local test/vet run was performed.

## Scope

- Static required-select placeholder option detection only.
- Keep tests beside the CSS implementation in root `css_test.go`.
- Do not change explicit `value` attribute semantics.

## Progress log

- Planned after Stage 242 review: the fallback currently concatenates raw descendant text and compares it directly with an empty string, so whitespace-only text is incorrectly considered a non-empty value.

## Commits

- Plan: `6cffa0ca29a90a8607cb4bf3fdbf038f505cd07b`.
- Implementation: `0293fdbd3e04f0333e82e7ec1bf02f8220e51863`.
- Follow-up correctness fix: `00bea5b7ffc0b4c1359ba94d53510fbc2833dffd` (reuse the repository's ASCII-whitespace trimmer for `size`).
- Tests: `2f7fd2aea34a98f3bef017818143acc24f557056`; additional `size` parsing regressions: `aa5d9ce42f469bdd669f4f08a75ad4562e37d187`.
- Verification: Stage 243 initial Ubuntu and Windows tests/vet passed; latest exact-head CI runs `50293783576` (Go) and `50293783575` (fuzz) are pending/in progress.
