# Stage 1766 — Standalone CSS media feature negation

## Scope

Verify the CSS Media Queries Level 4 standalone feature-level `not` path and its invalid-input boundaries.

## Coverage

Added six cases to the existing `TestCSSViewportMediaQueryClauseListsAndBooleanComposition` table:

- Negation when a supported feature evaluates false and when it evaluates true.
- Rejection of a feature-level negation combined with top-level `and`.
- Fail-closed handling for unknown features and invalid orientation values.
- Fail-closed handling when the viewport dimension required by the feature is unavailable.

No production behavior changed and no new test file was created.

## Verification

Pending user-local verification:

```powershell
go test . -run '^TestCSSViewportMediaQueryClauseListsAndBooleanComposition$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.
