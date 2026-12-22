# Stage 1262 — nested BFC and display:contents percentage width references

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a nested flow-root chain with containing-block widths of 800px, 400px, and 200px.
- [x] Verify percentage `min-width` and `max-width` use the innermost 200px containing block; 75% min (150px) overrides 60% max (120px).
- [x] Add nested `display: contents` wrappers with deliberately large padding/margins to verify they create no containing blocks or box edges.
- [x] Verify the promoted flow-root child resolves 75% min-width against its actual 800px containing block (600px).
- [x] Keep coverage in `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.
