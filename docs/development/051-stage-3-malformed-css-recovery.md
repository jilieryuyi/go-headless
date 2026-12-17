# Stage 051 — Malformed CSS declaration and rule recovery

## Goal

Protect CSS parsing from malformed declarations and selectors while ensuring later valid declarations and rules remain available to the cascade and layout engine.

## Existing parser behavior verified

The current parser already includes targeted recovery mechanisms:

- An unescaped newline terminates an invalid CSS string in declaration splitting and comment stripping.
- A semicolon can be treated as a recovery boundary for an unclosed component value when the following text begins a valid-looking declaration and no matching closer remains.
- Invalid selector lists are discarded per rule, while parsing continues with following rules.
- Quoted strings and escaped characters are respected while scanning declaration separators.

This stage adds focused regression coverage for these behaviors rather than duplicating parser logic.

## Regression coverage

Added `TestLayoutCSSMalformedDeclarationAndRuleRecovery` to `layout_test.go`.

Cases cover:

1. An unterminated quoted value followed by a valid overflow declaration on the next line.
2. An unclosed function-like component value followed by a valid declaration.
3. An invalid selector rule followed by a valid rule.
4. Quoted and escaped semicolons that must not split declarations.
5. A malformed component declaration with no recovery declaration, which must not establish a BFC.

The tests assert actual layout geometry to distinguish BFC containment from parent/child margin collapse. All layout tests remain in `layout_test.go`.

## Files

- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

No production parser change was needed in this stage because the inspected recovery paths were already implemented; the new tests lock their observable behavior.

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
