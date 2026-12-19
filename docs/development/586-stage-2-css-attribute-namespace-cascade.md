# Stage 586 — Attribute namespace and escaped-name cascade

## Goal
Audit CSS attribute selector matching and cascade behavior for escaped attribute names and namespace-qualified attributes.

## Scope
- Escaped attribute local names.
- Named, wildcard, and empty namespace forms.
- HTML/SVG attribute interactions where supported by the DOM model.
- Computed-style matching and specificity consistency.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Inspect current attribute namespace matching and existing tests.
- [ ] Add colocated matching/computed-style regression cases.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 587.

## Acceptance
- Escaped local names resolve consistently with their decoded identifiers.
- Namespace matching follows supported named/wildcard/empty namespace semantics.
- Computed-style cascade uses the same attribute matching and specificity semantics as direct selector matching.

## Status
PLANNED.
