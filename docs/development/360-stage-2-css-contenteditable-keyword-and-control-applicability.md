# Stage 360 — Contenteditable keyword parsing and form-control applicability

## Goal

Audit exact contenteditable enumerated-value matching and ensure the global contenteditable attribute does not override native input/textarea editability rules.

## Findings and changes

- Existing coverage expected `contenteditable=" TRUE "` to enable editing. Surrounding whitespace is not part of a valid enumerated keyword; the value is invalid and inherits from an ancestor (or remains non-editable without one).
- Updated `isCSSContentEditable` to perform ASCII case-insensitive keyword matching without trimming the attribute value.
- Updated TestCSSReadOnlyReadWriteContentEditableInheritance: whitespace-padded TRUE is now expected to inherit the non-editable state; mixed-case `true` and `plaintext-only` remain recognized.
- Added TestCSSContentEditableDoesNotOverrideNativeInputAndTextareaEditability. It verifies native input/textarea editability is governed by their own readonly/disabled state and input-type applicability, rather than a contenteditable attribute on the control or an editable ancestor.
- Changes are limited to `css.go` and `css_validity_container_test.go`.

## Plan and progress

- [x] Refresh main, roadmap, implementation, existing tests, and Actions.
- [x] Identify padded contenteditable keyword as a standards mismatch.
- [x] Correct the existing padded-value expectation and add inheritance coverage.
- [x] Add ASCII case-insensitive valid-keyword coverage and invalid-value inheritance.
- [x] Verify contenteditable attributes on input/textarea do not bypass native readonly/disabled and input-type applicability.
- [x] No unrelated production changes.
- [ ] Local Go tests/vet unavailable in this session; exact-head Actions pending.

## Validation

- Local `go test ./...` and `go vet ./...` were not run because no local Go workspace is available.
- Exact-head GitHub Actions will be checked; CI remains non-blocking.

## Status

PRODUCTION FIX AND REGRESSION TESTS COMMITTED; VALIDATION PENDING.
