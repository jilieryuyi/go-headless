# Stage 652 — CSS read-only/read-write control boundaries

## Plan
- Extend the existing `:read-only` / `:read-write` functional-selector coverage from inherited `contenteditable` state to HTML input and textarea applicability.
- Cover default editable text controls, readonly and disabled controls, disabled-fieldset inheritance, and input types to which readonly does not apply.
- Assert direct matching, specificity, selector serialization round-trips, and computed-style cascade.
- Keep all CSS tests colocated in the root `css_test.go`.

## Implementation
- Added `TestCSSReadOnlyReadWriteControlBoundaries` in `css_test.go`.
- No production behavior was changed; this stage adds regression coverage around the existing bounded implementation.

## Progress
- [x] Plan recorded before implementation.
- [x] Regression test added in the same module test file.
- [ ] Exact-head Go test/vet CI verification.
- [ ] Bounded CSS fuzz workflow verification.

## Verification policy
CI failures or queued jobs are recorded and investigated, but do not block unrelated development increments. This stage is not accepted until the exact code head passes the relevant checks.