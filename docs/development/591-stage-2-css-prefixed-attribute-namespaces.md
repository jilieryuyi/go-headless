# Stage 591 — Prefixed attribute namespaces

## Goal
Verify prefixed attribute names, especially XML namespace attributes, are parsed and matched as namespace-qualified attributes rather than unqualified names containing colons.

## Scope
- `xml:*` attribute namespace aliases.
- `xml:lang` and `xml:space`-style attributes.
- Literal colon characters in unqualified attribute names versus namespace separators.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed XML namespace alias handling and prefixed attribute parsing.
- [x] Archived this plan before implementation.
- [ ] Add and validate prefixed attribute namespace cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 592.

## Acceptance
- `xml|lang` matches attributes in the XML namespace.
- Unqualified `[xml\\:lang]` remains distinct from the namespace-qualified form.
- Namespace aliases and literal colons do not cross-match.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
