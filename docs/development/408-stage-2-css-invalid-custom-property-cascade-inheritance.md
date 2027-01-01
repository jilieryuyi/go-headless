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
- [x] Add `TestCSSInvalidWinningCustomPropertyUsesInheritedValue` in root `css_test.go` (`e317181`, fixture precedence correction `59e6338`) covering higher specificity, later source order, `!important`, explicit inheritance, descendant consumption, and unrelated inherited custom properties.
- [x] Existing cascade candidate selection and invalid-at-computed-value inheritance paths match the expected CSS behavior under code inspection; no `css.go` change was justified.
- [ ] Go CI [50420384686](https://github.com/jilieryuyi/go-headless/actions/runs/50420384686) and CSS fuzz [50420384980](https://github.com/jilieryuyi/go-headless/actions/runs/50420384980) are queued for test commit `59e6338`; local Go tests/vet have not been run in this environment. CI does not block Stage 409.

## Status

IMPLEMENTED; VALIDATION PENDING.
