# Stage 516 — Validate nested :has() rejection boundaries

## Goal

Ensure nested :has() is rejected wherever it appears inside a :has() relative selector, while quoted attribute values and escaped identifier punctuation do not create false positives.

## Scope and decisions

- Add focused parser regression tests in root css_test.go.
- Cover nested :has() through :is(), :where(), and :not().
- Cover :has-like text inside quoted attribute values and escaped class identifiers.
- Verify malformed nested forms are rejected without rejecting valid literal text.
- Change parser implementation only if tests demonstrate a defect.
- CI failures or delays do not block Stage 517.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

PLANNED.

- [ ] Add nested :has() rejection and false-positive boundary tests.
- [ ] Verify normalization and parser behavior.
- [ ] Record exact-head CI outcomes.
