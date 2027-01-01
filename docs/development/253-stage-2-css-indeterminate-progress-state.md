# Stage 253 — CSS :indeterminate progress state

## Goal

Add the static, markup-representable portion of the CSS `:indeterminate` pseudo-class: a `progress` element without a `value` attribute. Attribute presence, rather than numeric validity or emptiness, determines this state.

## Plan and progress

- [x] Add `:indeterminate` to the supported pseudo-class tokenizer/normalizer whitelist.
- [x] Match `progress` elements only when the `value` attribute is absent.
- [x] Add dedicated root-level `css_indeterminate_test.go` regressions.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Record exact-head CI outcomes and any unrelated failures without blocking later work.

## Scope and limitations

- A missing `value` attribute on `progress` is statically detectable and is covered.
- An empty or invalid-but-present `value` attribute is not treated as indeterminate by this implementation.
- Checkbox indeterminacy is an IDL/runtime state and cannot be inferred from static HTML attributes.
- Radio-group indeterminacy depends on runtime/form-owner grouping and remains outside this bounded increment. This stage does not claim full `:indeterminate` conformance.

## Files

- `css.go`: pseudo-class normalization and structural matching.
- `css_indeterminate_test.go`: colocated module-level regression tests.
- `docs/development/253-stage-2-css-indeterminate-progress-state.md`: this plan and progress record.

## Verification

- Implementation and tests committed; local execution is unavailable in this GitHub-only editing session.
- Exact-head Actions validation: pending.

## Status

- Implementation and regression tests committed; verification pending.
