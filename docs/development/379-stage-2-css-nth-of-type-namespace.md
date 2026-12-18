# Stage 379 — Namespace-aware :nth-of-type() matching

## Goal

Make `:nth-of-type()` and `:nth-last-of-type()` count siblings by expanded element type (namespace URI plus local name), rather than local name alone.

## Audit findings

- `matchesCSSNthPseudo` has an `ofType` branch for `:nth-of-type()` and `:nth-last-of-type()`.
- The current branch filters siblings only by `Data` (local element name), ignoring `Namespace`.
- SVG, HTML, and MathML elements with the same local name are therefore incorrectly counted as one type.
- Stage 378 already threads stylesheet namespace context into this matcher; this stage corrects the underlying sibling type comparison.
- Keep tests colocated in root `css_test.go`.

## Planned changes

- Compare both local element name and namespace URI when collecting same-type siblings.
- Preserve existing ASCII-insensitive local-name comparison and exact namespace URI comparison.
- Add mixed HTML/SVG/MathML tests for first/last/only and indexed nth-of-type behavior.
- Add a negative case proving same local names in different namespaces do not affect the index.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; failures or queued jobs do not block Stage 380.

## Progress

- [x] Audit nth-of-type sibling filtering and identify missing namespace comparison.
- [ ] Include namespace URI in same-type sibling filtering.
- [ ] Add colocated mixed-namespace nth-of-type regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

PLANNED; audit complete. Stage 378 validation remains independently tracked.
