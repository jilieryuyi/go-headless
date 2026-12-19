# Stage 408 — CSS custom-property cascade and invalid-value inheritance

## Goal

Verify that custom properties use the winning cascaded declaration before computed-value-time validation, and that an invalid winning local value falls back to the inherited computed value rather than reviving a lower-priority local declaration.

## Planned changes

- Audit custom-property candidate selection, CSS-wide keyword handling, cycle invalidation, and inherited-value restoration.
- Cover a lower-priority valid local declaration overridden by a higher-priority invalid declaration.
- Cover specificity, source order, and `!important` selection where practical, including a parent-provided inherited value.
- Verify that a descendant consumes the inherited custom property in an ordinary property and that unrelated custom properties remain unaffected.
- Keep tests in root `css_test.go`; modify `css.go` only if a regression proves cascade selection or invalid-at-computed-value handling is wrong.

## Progress

- [x] Confirmed Stage 407 test commit `ad48c343e838beb7e8757490fb889823fe0e1a5f` is on `main`; its Go CI and CSS fuzz runs are queued, and development continues independently.
- [x] Inspected existing inherited-invalid-value coverage; it tests self/mutual cycles and missing references but does not explicitly test a winning invalid declaration suppressing a lower-priority valid local declaration.
- [ ] Add root `css_test.go` integration coverage for invalid winning candidates across importance/source-order/specificity and inherited consumption.
- [ ] Fix only demonstrated defects; run focused tests where execution is available and record exact-head CI/fuzz separately. CI does not block Stage 409.

## Status

PLANNED.
