# Stage 227 — CSS :placeholder-shown pseudo-class

## Goal

Add static HTML matching for `:placeholder-shown` on supported input types and textarea elements.

## Plan and progress

- [x] Audit the selector normalization and form-state pseudo-class matching path.
- [x] Add colocated tests for empty/filled controls, placeholder presence, supported input types, and unsupported elements.
- [x] Implement static attribute/content-backed matching for input and textarea.
- [x] Add composition tests with `:required`, `:disabled`, and `:not()`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Supported input types: text (including omitted type), search, url, tel, email, and password.
- A missing or empty input value is treated as empty; a non-empty value suppresses the match.
- Textarea is considered empty when it has no non-empty text child.
- This is a static markup approximation; runtime value edits and browser autofill state are not modeled.
- All CSS regression tests remain in root `css_test.go`.

## Verification

- Implementation and test commits: pending.
- CI: pending; delays/failures do not block independent work.
