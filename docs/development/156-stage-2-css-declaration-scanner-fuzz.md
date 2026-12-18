# Stage 156 — CSS declaration scanner Fuzz and recovery boundaries

## Goal

Strengthen malformed inline-style declaration handling with bounded fuzzing. Ensure arbitrary and malformed declaration input never panics, repeated parsing is deterministic, and representative malformed components do not hide later valid declarations.

## Planned work

- [ ] Add `FuzzCSSDeclarationScannerDeterminism` to root `css_test.go`.
- [ ] Seed nested functions, brackets/braces, escaped delimiters, quoted semicolons/colons, comments, invalid UTF-8, and unterminated constructs.
- [ ] Assert deterministic `ParseInlineStyle` output and bounded input handling without imposing unsupported CSS grammar assumptions.
- [ ] Add focused recovery regression tests only if fuzzing or audit reveals a reproducible defect.
- [ ] Add a separate 30-second declaration-scanner Fuzz step to `.github/workflows/css-has-fuzz.yml`.
- [ ] Run all CSS Fuzz targets and cross-platform Go tests/vet.
- [ ] Keep all CSS declaration tests together in root `css_test.go`; update the total plan and roadmap as work progresses.

## Progress

Plan created before implementation. No production-code change is planned unless a reproducible defect is found.

## Validation

Pending.
