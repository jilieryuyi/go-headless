# Stage 731 — CSS `:dir(auto)` input-state conformance matrix

**Status: PLANNED**

## Context

The HTML Standard defines a specific set of input type states whose automatic directionality comes from the input value (Hidden, Text, Search, Telephone, URL, Email, Password, Submit Button, Reset Button, Button). Other input states use LTR for auto directionality. Existing selector fixtures cover several examples but do not provide a complete, focused matrix for both groups.

## Scope and acceptance criteria

- [ ] Add a table-driven regression in root `css_test.go` covering every value-derived input state.
- [ ] Cover representative non-value-derived states including checkbox, radio, file, image, number, range, color, date, month, week, time, and datetime-local.
- [ ] Verify ASCII case-insensitive type matching and invalid type fallback to the Text state.
- [ ] Verify empty and neutral-only values resolve to LTR for a non-empty control value only when appropriate to the HTML algorithm; empty value remains no strong direction and the caller's auto-direction fallback is LTR.
- [ ] Keep production changes out unless a matrix case reproduces a real mismatch.
- [ ] Record exact-head Go Test/Vet and CSS fuzz independently; do not block later development on CI delays or failures.

## Implementation plan

1. Archive this plan before changing tests.
2. Add a focused direct test of `cssFirstStrongDirection` using synthetic input nodes and value attributes.
3. Run exact-head Go Test/Vet and CSS fuzz; independently confirm Stage 730 fuzz status.
4. Update master plan, roadmap, and this record.

## Progress

- [x] Plan archived before implementation.
- [ ] Add complete input-state matrix.
- [ ] Record CI outcomes.
