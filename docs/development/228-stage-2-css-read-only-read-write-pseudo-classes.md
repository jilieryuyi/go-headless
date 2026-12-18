# Stage 228 — CSS :read-only / :read-write pseudo-classes

## Goal

Add static HTML matching for read-only and user-editable text controls.

## Plan and progress

- [x] Audit pseudo-class normalization and form-control state matching.
- [x] Add colocated css_test.go coverage for editable, readonly, disabled, and inherently non-editable controls.
- [x] Implement :read-write for text-like input types and textarea when not readonly or disabled.
- [x] Implement complementary :read-only matching for all other elements/control states in the supported static model.
- [x] Add composition regressions with :required, :disabled, and :not().
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Editable input types: text (including omitted type), search, url, tel, email, and password.
- Textarea is editable unless readonly or disabled directly/by an ancestor disabled fieldset.
- Checkbox, number, button, and other controls are treated as read-only in this static matcher.
- Contenteditable editing hosts and runtime editing state are not modeled.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending; CI delays/failures do not block independent work.
