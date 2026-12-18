# Stage 242 — CSS select placeholder display-size parsing

## Goal

Make required-select placeholder-label detection honor the HTML `size` attribute parsing boundary instead of treating malformed or zero values as the default display size of one.

## Plan and progress

- [x] Audit the display-size default and non-negative-integer parsing used by placeholder-label option applicability.
- [x] Keep the absent `size` attribute default distinct from present-but-invalid values.
- [x] Require a valid parsed display size of exactly one; reject zero, malformed values, and signed values such as `+1`.
- [x] Add colocated root `css_test.go` regressions for absent, `1`, `0`, malformed, `+1`, and `2` values.
- [ ] Run focused/full tests, vet, cross-platform CI, and bounded CSS fuzzing on the Stage 242 head; record results without blocking later stages.

## Scope

- Static select attributes and placeholder-label option applicability only.
- Keep tests beside the CSS implementation in root `css_test.go`.
- Do not broaden runtime form-control behavior beyond the current static matcher.

## Progress log

- Planned after reviewing Stage 241's `isCSSSelectPlaceholderOption` implementation: the current `Atoi` branch only excludes values greater than one, so zero and parse failures fall through as if the size attribute were absent.

## Commits

- Plan: `83cf43831d63076bd77181d3c890afcbbd39b375`.
- Implementation: `d4d23dfeae156bf9b4b0b80f1b2cb4b37772d050` (follow-up cleanup: `3b380ac6f239a29ac80b4393590bc67b71e60a44`).
- Later parsing correction: `00bea5b7ffc0b4c1359ba94d53510fbc2833dffd` uses `trimCSSWhitespace` so escaped whitespace is handled correctly; regression coverage is in `aa5d9ce42f469bdd669f4f08a75ad4562e37d187`.
- Tests: `7dfefb150cb2edb11d85e52715e044b9fefc3532`.
- Verification: Go run `50293351125` and CSS relative-selector fuzz run `50293351046` queued at record time; previous Stage 241 bounded CSS fuzz run `50290594802` completed successfully.
