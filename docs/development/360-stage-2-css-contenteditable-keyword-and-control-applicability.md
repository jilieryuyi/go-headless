# Stage 360 — Contenteditable keyword parsing and form-control applicability

## Goal

Audit exact contenteditable enumerated-value matching and ensure the global contenteditable attribute does not override native input/textarea editability rules.

## Findings

- Existing TestCSSReadOnlyReadWriteContentEditableInheritance expects `contenteditable=" TRUE "` to enable editing.
- `isCSSContentEditable` currently trims surrounding whitespace before matching enumerated keywords. HTML enumerated keyword matching is ASCII case-insensitive but does not normalize surrounding whitespace; a padded token is invalid and therefore inherits.
- `matchesCSSStructuralPseudo` intentionally evaluates input/textarea native readonly/disabled state separately from generic contenteditable inheritance. This boundary needs explicit regression coverage.

## Plan and progress

- [x] Refresh main, roadmap, implementation, existing tests, and Actions.
- [x] Identify padded contenteditable keyword as a likely standards mismatch.
- [ ] Correct the existing padded-value expectation and add inheritance case.
- [ ] Add tests for ASCII case-insensitive valid keywords and invalid values on nested contenteditable ancestors.
- [ ] Verify contenteditable attributes on input/textarea do not bypass native readonly/disabled and input-type applicability.
- [ ] Run available validation; document unavailable local Go tooling and exact-head Actions.
- [ ] Update roadmap and stage record.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
