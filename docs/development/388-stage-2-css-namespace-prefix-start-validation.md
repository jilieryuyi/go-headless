# Stage 388 — Validate leading hyphens in namespace prefixes

## Goal

Enforce CSS identifier start rules for namespace prefixes, particularly a leading hyphen.

## Audit findings

- `consumeCSSNamespacePrefixToken` currently permits a leading hyphen unconditionally.
- This accepts a lone `-` and prefixes beginning with hyphen followed by a digit, although neither is a valid CSS identifier start.
- CSS identifiers may begin with `--`, a hyphen followed by a name-start character, or a hyphen followed by a valid escape.
- Escaped digits after the hyphen remain valid, for example `-\\31` decodes to `-1`.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Tighten namespace-prefix start validation for a leading hyphen.
- Preserve valid double-hyphen, hyphen-plus-name-start, and hyphen-plus-escape forms.
- Add direct parser regressions for invalid and valid leading-hyphen forms.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 389.

## Progress

- [x] Audit namespace prefix start handling and identify unconditional leading-hyphen acceptance.
- [x] Enforce valid CSS identifier starts after a leading hyphen (`dd0971f`).
- [x] Add colocated valid/invalid prefix regressions in `css_test.go` (`dcf61c6`).
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing for latest main HEAD `dcf61c6f420083f695aabc60f38e2cbafb873ff3`.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; exact-head validation pending. Stage 387 validation remains independently tracked.
