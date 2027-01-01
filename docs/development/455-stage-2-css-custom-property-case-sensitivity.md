# Stage 455 — CSS custom-property name case sensitivity

## Goal

Lock down case-sensitive custom-property lookup during `var()` substitution, including escaped identifiers whose decoded names differ only by case.

## Planned changes

- Audit custom-property declaration storage, inherited map construction, and `resolveCSSCustomPropertyWithCycle` lookup for accidental case folding.
- Add tests proving `--Tone` and `--tone` are distinct declarations and references.
- Add a fallback test proving a case-mismatched reference uses its fallback rather than resolving another property's value.
- Add an escaped-name control proving escape decoding preserves case while normalizing only CSS escapes.
- Keep tests in root `css_test.go`; modify implementation only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 456.

## Progress

- [x] Audit declaration storage and `resolveCSSCustomPropertyWithCycle` lookup: names are used as exact map keys and are not case-folded; CSS escape decoding preserves case.
- [x] Add `TestCSSCustomPropertyNamesAreCaseSensitive` in root `css_test.go`, covering `--Tone` vs `--tone`, consumer lookups, mismatched-case fallback, and escaped-name decoding. Corrected the escaped-name fixture to use a single CSS escape backslash in commit `df604bab0108ee1d2879d68a50420d7491909ffe`.
- [x] No implementation change indicated by audit; exact-key lookup already preserves case.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Corrected test-head `df604bab0108ee1d2879d68a50420d7491909ffe` checked; Go [50427411530](https://github.com/jilieryuyi/go-headless/actions/runs/50427411530) queued; CSS fuzz [50427411533](https://github.com/jilieryuyi/go-headless/actions/runs/50427411533) in progress.

## Status

IMPLEMENTED; VALIDATION PENDING.
