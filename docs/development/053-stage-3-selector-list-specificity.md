# Stage 053 — Selector-list validity and specificity

## Goal

Verify comma-separated selector lists are evaluated member by member, invalid members do not suppress valid members, and cascade specificity is taken from the selector that actually matches the element.

## Parser and cascade inspection

The selector pipeline separates comma-delimited members, parses each member independently, and retains valid selectors. During cascade evaluation, each matching selector contributes a candidate using its own specificity. This avoids incorrectly assigning the maximum specificity of an entire selector list to every matching member.

No production change was required for the behavior covered in this stage; regression tests document the existing implementation.

## Regression coverage

Added `TestLayoutCSSSelectorListValidityAndSpecificity` to `layout_test.go`.

Cases cover:

1. A matching selector applying when another list member does not match.
2. An invalid selector member being ignored while a valid member remains effective.
3. Specificity being calculated from the matching selector rather than the list's maximum specificity.
4. The most specific matching member winning against a later lower-specificity rule.
5. A selector list containing only invalid members having no effect, while a later valid rule still applies.

Each case checks BFC and parent/child margin-collapse geometry. Layout tests remain consolidated in `layout_test.go`.

## Files

- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
